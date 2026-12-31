package service

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/core/manager"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/util"
	"github.com/Sownix21/xS-UI/util/common"

	"gorm.io/gorm"
)

type ClientService struct{}

// Older API clients omit these fields on a full edit. Only an explicit zero
// clears an existing limit.
type limitFields struct {
	DisabledFormats *uint32 `json:"disabledFormats"`
	DeviceLimit     *uint32 `json:"deviceLimit"`
	DeviceStrict    *bool   `json:"deviceStrict"`
	UploadMbps      *uint32 `json:"uploadMbps"`
	DownloadMbps    *uint32 `json:"downloadMbps"`

	MonthDay    *int    `json:"resetMonthDay"`
	IPs         *uint32 `json:"ipLimit"`
	Connections *uint32 `json:"connectionLimit"`
}

func (s *ClientService) Get(id string) (*[]model.Client, error) {
	if id == "" {
		return s.GetAll()
	}
	return s.getById(id)
}

func (s *ClientService) getById(id string) (*[]model.Client, error) {
	db := database.GetDB()
	var client []model.Client
	err := db.Model(model.Client{}).Where("id in ?", strings.Split(id, ",")).Scan(&client).Error
	if err != nil {
		return nil, err
	}

	return &client, nil
}

func (s *ClientService) GetAll() (*[]model.Client, error) {
	db := database.GetDB()
	var clients []model.Client
	err := db.Model(model.Client{}).
		Select("`id`, `enable`, `name`, `desc`, `group`, `remark`, `inbounds`, `up`, `down`, `volume`, `ip_limit`, `connection_limit`, disabled_formats, device_limit, device_strict, upload_mbps, download_mbps, `expiry`, `created_at`, `online_at`").
		Scan(&clients).Error
	if err != nil {
		return nil, err
	}
	return &clients, nil
}

// validateClientName rejects empty names, globally duplicate names and a
// rename away from a name that a rule's auth_user still selects alone, then
// stores the trimmed name back on the client.
func (s *ClientService) validateClientName(tx *gorm.DB, client *model.Client) error {
	if client == nil {
		return common.NewError("missing client")
	}
	name := strings.TrimSpace(client.Name)
	if name == "" {
		return common.NewError("client name must not be empty")
	}
	query := tx.Unscoped().Model(model.Client{}).Where("name = ?", name)
	if client.Id != 0 {
		query = query.Where("id != ?", client.Id)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return common.NewErrorf("client name %q is already in use", name)
	}
	if client.DisabledFormats > AllFormats {
		return common.NewError("invalid format mask")
	}
	if client.ResetMonthDay < 0 || client.ResetMonthDay > 31 {
		return common.NewError("billing day must be between 1 and 31, or zero for a fixed interval")
	}

	if client.Id != 0 {
		// The core knows a client's connections by this name: it is their auth_user.
		var oldName string
		err := tx.Model(model.Client{}).Select("name").Where("id = ?", client.Id).Find(&oldName).Error
		if err != nil {
			return err
		}
		if err = checkRuleSelectors(tx, "client", "auth_user", oldName, name); err != nil {
			return err
		}
	}
	client.Name = name
	return nil
}

func (s *ClientService) Save(tx *gorm.DB, act string, data json.RawMessage, hostname string) ([]uint, error) {
	var err error
	var inboundIds []uint

	switch act {
	case "setLimits":
		var patch struct {
			IDs []uint `json:"ids"`
			limitFields
		}
		if err := json.Unmarshal(data, &patch); err != nil {
			return nil, err
		}
		updates := map[string]any{}
		if patch.DisabledFormats != nil {
			if *patch.DisabledFormats > AllFormats {
				return nil, common.NewError("invalid format mask")
			}
			updates["disabled_formats"] = *patch.DisabledFormats
		}
		if patch.DeviceLimit != nil {
			updates["device_limit"] = *patch.DeviceLimit
		}
		if patch.DeviceStrict != nil {
			updates["device_strict"] = *patch.DeviceStrict
		}
		if patch.UploadMbps != nil {
			updates["upload_mbps"] = *patch.UploadMbps
		}
		if patch.DownloadMbps != nil {
			updates["download_mbps"] = *patch.DownloadMbps
		}
		if patch.IPs != nil {
			updates["ip_limit"] = *patch.IPs
		}
		if patch.Connections != nil {
			updates["connection_limit"] = *patch.Connections
		}
		if len(patch.IDs) == 0 || len(updates) == 0 {
			return nil, common.NewError("select clients and at least one limit")
		}
		// The caller's transaction covers every batch. A missing client aborts them all.
		for len(patch.IDs) > 0 {
			n := min(500, len(patch.IDs))
			result := tx.Model(&model.Client{}).Where("id IN ?", patch.IDs[:n]).Updates(updates)
			if result.Error != nil {
				return nil, result.Error
			}
			if result.RowsAffected != int64(n) {
				return nil, common.NewError("client selection changed; reload and try again")
			}
			patch.IDs = patch.IDs[n:]
		}
	case "new", "edit":
		var client model.Client
		err = json.Unmarshal(data, &client)
		if err != nil {
			return nil, err
		}
		if err = s.validateClientName(tx, &client); err != nil {
			return nil, err
		}
		if act == "edit" {
			// Find changed inbounds
			var fields limitFields
			if err = json.Unmarshal(data, &fields); err != nil {
				return nil, err
			}
			inboundIds, err = s.findInboundsChanges(tx, &client, false, fields)
			if err != nil {
				return nil, err
			}
			// Preserve managed timestamps (immutable createdAt, stats-managed onlineAt)
			s.preserveServerOwnedFields(tx, &client)
		} else {
			if err = setConfigIdentity(&client, nil); err != nil {
				return nil, err
			}
			if client.Id != 0 {
				return nil, common.NewError("new client cannot specify an id")
			}
			client.NextReset = initialReset(client.ResetMonthDay, client.NextReset)
			client.PortalKey = model.NewAccessToken()
			client.SubscriptionToken = model.NewAccessToken()
			client.LegacyLinkDisabled = true
			client.CreatedAt = time.Now().Unix()
			err = json.Unmarshal(client.Inbounds, &inboundIds)
			if err != nil {
				return nil, err
			}
		}
		err = s.updateLinksWithFixedInbounds(tx, []*model.Client{&client}, hostname)
		if err != nil {
			return nil, err
		}
		if err = prepareMonthlyReset(tx, &client); err != nil {
			return nil, err
		}
		err = tx.Save(&client).Error
		if err != nil {
			return nil, err
		}
	case "addbulk":
		var clients []*model.Client
		err = json.Unmarshal(data, &clients)
		if err != nil {
			return nil, err
		}
		now := time.Now().Unix()
		// Every client is validated before any of them is written, so the
		// batch has to be checked against itself as well as against the table.
		seen := make(map[string]bool, len(clients))
		for _, client := range clients {
			if err = s.validateClientName(tx, client); err != nil {
				return nil, err
			}
			if seen[client.Name] {
				return nil, common.NewErrorf("duplicate client name %q in request", client.Name)
			}
			seen[client.Name] = true
			if err = setConfigIdentity(client, nil); err != nil {
				return nil, err
			}
			if client.Id != 0 {
				return nil, common.NewError("new client cannot specify an id")
			}
			client.NextReset = initialReset(client.ResetMonthDay, client.NextReset)
			client.PortalKey = model.NewAccessToken()
			client.SubscriptionToken = model.NewAccessToken()
			client.LegacyLinkDisabled = true
			client.CreatedAt = now
			var ids []uint
			if err = json.Unmarshal(client.Inbounds, &ids); err != nil {
				return nil, err
			}
			inboundIds = common.UnionUintArray(inboundIds, ids)
		}
		err = s.updateLinksWithFixedInbounds(tx, clients, hostname)
		if err != nil {
			return nil, err
		}
		for _, client := range clients {
			if err = prepareMonthlyReset(tx, client); err != nil {
				return nil, err
			}
		}
		err = tx.Save(clients).Error
		if err != nil {
			return nil, err
		}
	case "editbulk":
		var clients []*model.Client
		err = json.Unmarshal(data, &clients)
		if err != nil {
			return nil, err
		}
		var fields []limitFields
		if err = json.Unmarshal(data, &fields); err != nil {
			return nil, err
		}
		seen := make(map[string]bool, len(clients))
		for i, client := range clients {
			if err = s.validateClientName(tx, client); err != nil {
				return nil, err
			}
			if seen[client.Name] {
				return nil, common.NewErrorf("duplicate client name %q in request", client.Name)
			}
			seen[client.Name] = true
			changedInboundIds, err := s.findInboundsChanges(tx, client, true, fields[i])
			if err != nil {
				return nil, err
			}
			if err = setConfigIdentity(client, nil); err != nil {
				return nil, err
			}
			s.preserveServerOwnedFields(tx, client)
			if len(changedInboundIds) > 0 {
				inboundIds = common.UnionUintArray(inboundIds, changedInboundIds)
			}
		}
		if len(inboundIds) > 0 {
			err = s.updateLinksWithFixedInbounds(tx, clients, hostname)
			if err != nil {
				return nil, err
			}
		}
		for _, client := range clients {
			if err = prepareMonthlyReset(tx, client); err != nil {
				return nil, err
			}
		}
		err = tx.Save(clients).Error
		if err != nil {
			return nil, err
		}
	case "migrateLink", "rotateLink", "disableLegacy":
		var id uint
		if err := json.Unmarshal(data, &id); err != nil {
			return nil, err
		}
		q := tx.Model(&model.Client{}).Where("id = ?", id)
		var result *gorm.DB
		switch act {
		case "migrateLink":
			result = q.Where("subscription_token = ''").Update("subscription_token", model.NewAccessToken())
		case "rotateLink":
			result = q.Where("subscription_token <> ''").Updates(map[string]any{"subscription_token": model.NewAccessToken(), "legacy_link_disabled": true, "portal_key": model.NewAccessToken(), "legacy_portal_key": ""})
		case "disableLegacy":
			result = q.Where("subscription_token <> '' AND legacy_link_disabled = false").Update("legacy_link_disabled", true)
		}
		if result.Error != nil {
			return nil, result.Error
		}
		if result.RowsAffected != 1 {
			return nil, common.NewError("subscription link state has changed; reload the client")
		}
	case "delbulk":
		var ids []uint
		err = json.Unmarshal(data, &ids)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			var client model.Client
			err = tx.Where("id = ?", id).First(&client).Error
			if err != nil {
				return nil, err
			}
			var clientInbounds []uint
			err = json.Unmarshal(client.Inbounds, &clientInbounds)
			if err != nil {
				return nil, err
			}
			inboundIds = common.UnionUintArray(inboundIds, clientInbounds)
		}
		err = tx.Unscoped().Where("id in ? AND archived_at IS NULL", ids).Delete(model.Client{}).Error
		if err != nil {
			return nil, err
		}
	case "del":
		var id uint
		err = json.Unmarshal(data, &id)
		if err != nil {
			return nil, err
		}
		var client model.Client
		err = tx.Where("id = ?", id).First(&client).Error
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(client.Inbounds, &inboundIds)
		if err != nil {
			return nil, err
		}
		err = tx.Unscoped().Where("id = ? AND archived_at IS NULL", id).Delete(model.Client{}).Error
		if err != nil {
			return nil, err
		}
	default:
		return nil, common.NewErrorf("unknown action: %s", act)
	}

	return inboundIds, nil
}

// preserveServerOwnedFields restores the columns the panel maintains itself.
// The traffic counters matter as much as the timestamps: the stats job writes
// up/down every ten seconds, so a stale form would roll them back.
func (s *ClientService) preserveServerOwnedFields(tx *gorm.DB, client *model.Client) {
	var existing model.Client
	if err := tx.Model(model.Client{}).
		Select("created_at", "online_at", "up", "down", "total_up", "total_down").
		Where("id = ?", client.Id).First(&existing).Error; err != nil {
		return
	}
	client.CreatedAt = existing.CreatedAt
	client.OnlineAt = existing.OnlineAt

	if client.Up == 0 && client.Down == 0 {
		client.TotalUp = existing.TotalUp + existing.Up
		client.TotalDown = existing.TotalDown + existing.Down
		return
	}

	client.Up = existing.Up
	client.Down = existing.Down
	client.TotalUp = existing.TotalUp
	client.TotalDown = existing.TotalDown
}

func linkRemark(prefix bool, remark string) string {
	if !prefix {
		return ""
	}
	return remark
}

func clientNameJSON(name string) json.RawMessage {
	encoded, err := json.Marshal(name)
	if err != nil {
		// json.Marshal of a string cannot fail, but never emit broken JSON.
		return json.RawMessage(`""`)
	}
	return json.RawMessage(encoded)
}

func (s *ClientService) updateLinksWithFixedInbounds(tx *gorm.DB, clients []*model.Client, hostname string) error {
	remarkPrefix := (&SettingService{}).SubRemarkPrefix(tx)
	clientInboundIds := make([][]uint, len(clients))
	var allIds []uint
	for i, client := range clients {
		var ids []uint
		if err := json.Unmarshal(client.Inbounds, &ids); err != nil {
			return err
		}
		clientInboundIds[i] = ids
		allIds = common.UnionUintArray(allIds, ids)
	}

	// Zero inbounds means removing local links only
	var inbounds []model.Inbound
	if len(allIds) > 0 {
		err := tx.Model(model.Inbound{}).Preload("Tls").Where("id in ? and type in ?", allIds, util.InboundTypeWithLink).Find(&inbounds).Error
		if err != nil {
			return err
		}
	}
	inboundById := make(map[uint]*model.Inbound, len(inbounds))
	for i := range inbounds {
		inboundById[inbounds[i].Id] = &inbounds[i]
	}

	for index, client := range clients {
		var clientLinks []map[string]string
		if err := json.Unmarshal(client.Links, &clientLinks); err != nil {
			return err
		}

		newClientLinks := []map[string]string{}
		for _, id := range clientInboundIds[index] {
			inbound, ok := inboundById[id]
			if !ok {
				continue
			}
			if err := ensureForward(client, inbound.Type); err != nil {
				return err
			}
			newLinks := util.LinkGenerator(client.Config, inbound, hostname, linkRemark(remarkPrefix, client.Remark))
			for _, newLink := range newLinks {
				newClientLinks = append(newClientLinks, map[string]string{
					"remark": inbound.Tag,
					"type":   "local",
					"uri":    newLink,
				})
			}
		}

		// Add non local links
		for _, clientLink := range clientLinks {
			if clientLink["type"] != "local" {
				newClientLinks = append(newClientLinks, clientLink)
			}
		}

		links, err := json.MarshalIndent(newClientLinks, "", "  ")
		if err != nil {
			return err
		}
		clients[index].Links = links
	}
	return nil
}

func (s *ClientService) UpdateClientsOnInboundAdd(tx *gorm.DB, initIds string, inboundId uint, hostname string) error {
	remarkPrefix := (&SettingService{}).SubRemarkPrefix(tx)
	clientIds := strings.Split(initIds, ",")
	var clients []model.Client
	err := tx.Model(model.Client{}).Where("id in ?", clientIds).Find(&clients).Error
	if err != nil {
		return err
	}
	var inbound model.Inbound
	err = tx.Model(model.Inbound{}).Preload("Tls").Where("id = ?", inboundId).Find(&inbound).Error
	if err != nil {
		return err
	}
	for _, client := range clients {
		// Add inbounds
		var clientInbounds []uint
		json.Unmarshal(client.Inbounds, &clientInbounds)
		clientInbounds = append(clientInbounds, inboundId)
		client.Inbounds, err = json.MarshalIndent(clientInbounds, "", "  ")
		if err != nil {
			return err
		}
		// Add links
		var clientLinks, newClientLinks []map[string]string
		json.Unmarshal(client.Links, &clientLinks)
		if err := ensureForward(&client, inbound.Type); err != nil {
			return err
		}
		newLinks := util.LinkGenerator(client.Config, &inbound, hostname, linkRemark(remarkPrefix, client.Remark))
		for _, newLink := range newLinks {
			newClientLinks = append(newClientLinks, map[string]string{
				"remark": inbound.Tag,
				"type":   "local",
				"uri":    newLink,
			})
		}
		for _, clientLink := range clientLinks {
			if clientLink["remark"] != inbound.Tag {
				newClientLinks = append(newClientLinks, clientLink)
			}
		}

		client.Links, err = json.MarshalIndent(newClientLinks, "", "  ")
		if err != nil {
			return err
		}
		err = tx.Save(&client).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *ClientService) UpdateClientsOnInboundDelete(tx *gorm.DB, id uint, tag string) error {
	var clientIds []uint
	err := tx.Raw("SELECT clients.id FROM clients, json_each(CAST(clients.inbounds AS TEXT)) AS je WHERE je.value = ?", id).Scan(&clientIds).Error
	if err != nil {
		return err
	}
	if len(clientIds) == 0 {
		return nil
	}
	var clients []model.Client
	err = tx.Model(model.Client{}).Where("id IN ?", clientIds).Find(&clients).Error
	if err != nil {
		return err
	}
	for _, client := range clients {
		// Delete inbounds
		var clientInbounds, newClientInbounds []uint
		json.Unmarshal(client.Inbounds, &clientInbounds)
		for _, clientInbound := range clientInbounds {
			if clientInbound != id {
				newClientInbounds = append(newClientInbounds, clientInbound)
			}
		}
		client.Inbounds, err = json.MarshalIndent(newClientInbounds, "", "  ")
		if err != nil {
			return err
		}
		// Delete links
		var clientLinks, newClientLinks []map[string]string
		json.Unmarshal(client.Links, &clientLinks)
		for _, clientLink := range clientLinks {
			if clientLink["remark"] != tag {
				newClientLinks = append(newClientLinks, clientLink)
			}
		}
		client.Links, err = json.MarshalIndent(newClientLinks, "", "  ")
		if err != nil {
			return err
		}
		err = tx.Save(&client).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *ClientService) UpdateLinksByInboundChange(tx *gorm.DB, inbounds *[]model.Inbound, hostname string, oldTag string) error {
	remarkPrefix := (&SettingService{}).SubRemarkPrefix(tx)
	var err error
	for _, inbound := range *inbounds {
		var clientIds []uint
		err = tx.Raw("SELECT clients.id FROM clients, json_each(CAST(clients.inbounds AS TEXT)) AS je WHERE je.value = ?", inbound.Id).Scan(&clientIds).Error
		if err != nil {
			return err
		}
		if len(clientIds) == 0 {
			continue
		}
		var clients []model.Client
		err = tx.Model(model.Client{}).Where("id IN ?", clientIds).Find(&clients).Error
		if err != nil {
			return err
		}
		for _, client := range clients {
			var clientLinks, newClientLinks []map[string]string
			json.Unmarshal(client.Links, &clientLinks)
			if err := ensureForward(&client, inbound.Type); err != nil {
				return err
			}
			newLinks := util.LinkGenerator(client.Config, &inbound, hostname, linkRemark(remarkPrefix, client.Remark))
			for _, newLink := range newLinks {
				newClientLinks = append(newClientLinks, map[string]string{
					"remark": inbound.Tag,
					"type":   "local",
					"uri":    newLink,
				})
			}
			for _, clientLink := range clientLinks {
				if clientLink["type"] != "local" || (clientLink["remark"] != inbound.Tag && clientLink["remark"] != oldTag) {
					newClientLinks = append(newClientLinks, clientLink)
				}
			}

			client.Links, err = json.MarshalIndent(newClientLinks, "", "  ")
			if err != nil {
				return err
			}
			err = tx.Save(&client).Error
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// Rows per statement for the deplete job. SQLite binds at most 32766 variables
// in one statement; at 21 per client and 5 per change these stay far below it,
// so a run with thousands of clients due at once commits instead of failing.
const (
	clientSaveBatch    = 500
	changesInsertBatch = 1000
)

func (s *ClientService) DepleteClients() ([]uint, error) {
	db := database.GetDB()
	dt := time.Now().Unix()
	var inboundIds []uint
	var changed bool
	err := db.Transaction(func(tx *gorm.DB) error {
		var err error
		inboundIds, changed, err = s.resetClients(tx, dt)
		if err != nil {
			return err
		}
		var clients []model.Client
		var changes []model.Changes
		// Deplete clients
		err = tx.Model(model.Client{}).Where("enable = true AND ((volume >0 AND up+down > volume) OR (expiry > 0 AND expiry < ?))", dt).Scan(&clients).Error
		if err != nil {
			return err
		}

		for _, client := range clients {
			kind := "quota.used"
			if client.Expiry > 0 && client.Expiry <= dt {
				kind = "quota.expired"
			}
			RecordEvent(tx, kind, client.Name)
			logger.Debug("Client ", client.Name, " is going to be disabled")
			var userInbounds []uint
			json.Unmarshal(client.Inbounds, &userInbounds)
			// Find changed inbounds
			inboundIds = common.UnionUintArray(inboundIds, userInbounds)
			changes = append(changes, model.Changes{
				DateTime: dt,
				Actor:    "DepleteJob",
				Key:      "clients",
				Action:   "disable",
				Obj:      clientNameJSON(client.Name),
			})
		}

		// Save changes
		if len(changes) > 0 {
			err = tx.Model(model.Client{}).Where("enable = true AND ((volume >0 AND up+down > volume) OR (expiry > 0 AND expiry < ?))", dt).Updates(map[string]any{"enable": false, "depleted": true}).Error
			if err != nil {
				return err
			}
			err = recordChanges(tx, changes...)
			if err != nil {
				return err
			}
			changed = true
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	if changed {
		MarkUpdated()
	}
	return inboundIds, nil
}

func (s *ClientService) ResetClients(db *gorm.DB, dt int64) ([]uint, error) {
	var ids []uint
	var changed bool
	err := db.Transaction(func(tx *gorm.DB) error {
		var err error
		ids, changed, err = s.resetClients(tx, dt)
		return err
	})
	if err != nil {
		return nil, err
	}
	if changed {
		MarkUpdated()
	}
	return ids, nil
}

func (s *ClientService) resetClients(tx *gorm.DB, dt int64) ([]uint, bool, error) {
	var err error
	var resetClients, allClients []*model.Client
	var changes []model.Changes
	var inboundIds []uint
	// Set delay start without periodic reset
	err = tx.Model(model.Client{}).
		Where("enable = true AND delay_start = true AND auto_reset = false AND (Up + Down) > 0").Find(&resetClients).Error
	if err != nil {
		return nil, false, err
	}
	for _, client := range resetClients {
		client.Expiry = dt + (int64(client.ResetDays) * 86400)
		client.DelayStart = false
		changes = append(changes, model.Changes{
			DateTime: dt,
			Actor:    "ResetJob",
			Key:      "clients",
			Action:   "reset",
			Obj:      clientNameJSON(client.Name),
		})
	}
	allClients = append(allClients, resetClients...)

	// Set delay start with periodic reset
	err = tx.Model(model.Client{}).
		Where("enable = true AND delay_start = true AND auto_reset = true AND (Up + Down) > 0").Find(&resetClients).Error
	if err != nil {
		return nil, false, err
	}
	for _, client := range resetClients {
		client.NextReset, err = nextClientReset(tx, client, dt)
		if err != nil {
			return nil, false, err
		}
		client.DelayStart = false
		changes = append(changes, model.Changes{
			DateTime: dt,
			Actor:    "ResetJob",
			Key:      "clients",
			Action:   "reset",
			Obj:      clientNameJSON(client.Name),
		})
	}
	allClients = append(allClients, resetClients...)

	// reset_days > 0 is a backstop: at zero, NextReset becomes dt + 0 == dt, so
	// the row matches every minute and the volume quota is never reached.
	err = tx.Model(model.Client{}).
		Where("delay_start = false AND auto_reset = true AND (reset_days > 0 OR reset_month_day > 0) AND next_reset <= ?", dt).Find(&resetClients).Error
	if err != nil {
		return nil, false, err
	}
	for _, client := range resetClients {
		client.NextReset, err = nextClientReset(tx, client, dt)
		if err != nil {
			return nil, false, err
		}
		reenable := resetReenables(client, dt)
		client.TotalUp += client.Up
		client.TotalDown += client.Down
		client.Up = 0
		client.Down = 0
		changes = append(changes, model.Changes{
			DateTime: dt,
			Actor:    "ResetJob",
			Key:      "clients",
			Action:   "reset",
			Obj:      clientNameJSON(client.Name),
		})
		if reenable {
			client.Enable = true
			client.Depleted = false
			var clientInboundIds []uint
			json.Unmarshal(client.Inbounds, &clientInboundIds)
			inboundIds = common.UnionUintArray(inboundIds, clientInboundIds)
		}
	}
	allClients = append(allClients, resetClients...)

	// Save clients
	for chunk := range slices.Chunk(allClients, clientSaveBatch) {
		err = tx.Save(chunk).Error
		if err != nil {
			return nil, false, err
		}
	}

	// Save changes
	if len(changes) > 0 {
		err = recordChanges(tx, changes...)
		if err != nil {
			return nil, false, err
		}
	}
	return inboundIds, len(changes) > 0, nil
}

// resetReenables tells whether resetting a client's traffic should also switch
// it back on. A client can be disabled for three reasons: it used up its
// volume, it passed its expiry, or the operator turned it off. Zeroing the
// counters removes only the first reason, so the answer is yes only for a
// disabled client that is over its volume and has not expired. The limits are
// the ones DepleteClients applies. resetReenablesSQL states the same test for
// a bulk query.
func resetReenables(client *model.Client, dt int64) bool {
	return !client.Enable && client.Depleted && client.Volume > 0 && client.Up+client.Down > client.Volume &&
		!(client.Expiry > 0 && client.Expiry < dt)
}

const resetReenablesSQL = "enable = false AND depleted = true AND volume > 0 AND up + down > volume AND NOT (expiry > 0 AND expiry < ?)"

// ResetAllClientsTraffic zeroes up/down for every client (accumulating into the
// total counters) and, in the same bulk update, re-enables the clients that
// were disabled because they exceeded their volume. Clients the operator
// turned off and expired clients are left disabled. Used by the global periodic
// traffic reset. Returns the inbounds of the clients it re-enabled, whose users
// the caller updates in the running core.
func (s *ClientService) ResetAllClientsTraffic() ([]uint, error) {
	db := database.GetDB()
	dt := time.Now().Unix()
	var inboundIds []uint
	var changed bool

	err := db.Transaction(func(tx *gorm.DB) error {
		var reenabled []model.Client
		if err := tx.Model(model.Client{}).Select("inbounds").Where(resetReenablesSQL, dt).Find(&reenabled).Error; err != nil {
			return err
		}
		for _, client := range reenabled {
			var userInbounds []uint
			json.Unmarshal(client.Inbounds, &userInbounds)
			inboundIds = common.UnionUintArray(inboundIds, userInbounds)
		}

		// Every client to re-enable is over its volume and therefore has
		// traffic, so this condition covers it. The CASE is evaluated against
		// the counters the row held before this statement cleared them.
		result := tx.Model(model.Client{}).
			Where("(up + down) > 0").
			UpdateColumns(map[string]interface{}{
				"total_up":   gorm.Expr("total_up + up"),
				"total_down": gorm.Expr("total_down + down"),
				"up":         0,
				"down":       0,
				"depleted":   gorm.Expr("CASE WHEN "+resetReenablesSQL+" THEN false ELSE depleted END", dt),
				"enable":     gorm.Expr("CASE WHEN "+resetReenablesSQL+" THEN true ELSE enable END", dt),
			})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected > 0 {
			if err := recordChanges(tx, model.Changes{
				DateTime: dt,
				Actor:    "ResetTrafficJob",
				Key:      "clients",
				Action:   "reset",
				Obj:      json.RawMessage("\"all\""),
			}); err != nil {
				return err
			}
			changed = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if changed {
		MarkUpdated()
	}
	return inboundIds, nil
}

func setConfigIdentity(client *model.Client, previous json.RawMessage) error {
	if len(client.Config) == 0 {
		client.Config = previous
	}
	if client.Name == "" || len(client.Config) < 2 {
		return nil
	}
	var configs map[string]map[string]interface{}
	if err := json.Unmarshal(client.Config, &configs); err != nil {
		return err
	}
	// Legacy API clients omit the new sections. Preserve key-only access
	// and existing Telegram links unless a replacement is supplied.
	if len(previous) > 0 && (configs["ssh"] == nil || configs["mtproxy"] == nil) {
		var old map[string]map[string]any
		if err := json.Unmarshal(previous, &old); err != nil {
			return err
		}
		if configs == nil {
			configs = old
		}
		for _, kind := range []string{"ssh", "mtproxy"} {
			if _, supplied := configs[kind]; !supplied && old[kind] != nil {
				configs[kind] = old[kind]
			}
		}
	}
	for _, cfg := range configs {
		if _, ok := cfg["name"]; ok {
			cfg["name"] = client.Name
		} else if _, ok := cfg["username"]; ok {
			cfg["username"] = client.Name
		}
	}
	newConfig, err := json.Marshal(configs)
	if err != nil {
		return err
	}
	client.Config = newConfig
	return nil
}

func (s *ClientService) findInboundsChanges(tx *gorm.DB, client *model.Client, fillOmitted bool, fields limitFields) ([]uint, error) {
	var err error
	var oldClient model.Client
	var oldInboundIds, newInboundIds []uint
	err = tx.Model(model.Client{}).Where("id = ?", client.Id).First(&oldClient).Error
	if err != nil {
		return nil, err
	}
	client.Depleted = !oldClient.Enable && !client.Enable && oldClient.Depleted
	client.ArchiveHold = oldClient.ArchiveHold
	client.PortalKey = oldClient.PortalKey
	client.LegacyPortalKey = oldClient.LegacyPortalKey
	client.SubscriptionToken = oldClient.SubscriptionToken
	client.LegacyLinkDisabled = oldClient.LegacyLinkDisabled
	if fields.MonthDay == nil {
		client.ResetMonthDay = oldClient.ResetMonthDay
	}
	if client.AutoReset && client.ResetMonthDay == oldClient.ResetMonthDay && client.ResetMonthDay > 0 && oldClient.AutoReset {
		client.NextReset = oldClient.NextReset
	} else if client.ResetMonthDay > 0 {
		client.NextReset = 0
	} else if oldClient.ResetMonthDay > 0 && client.AutoReset && !client.DelayStart {
		client.NextReset = time.Now().Unix() + int64(max(1, client.ResetDays))*86400
	}
	if fields.DisabledFormats == nil {
		client.DisabledFormats = oldClient.DisabledFormats
	}
	if fields.DeviceLimit == nil {
		client.DeviceLimit = oldClient.DeviceLimit
	}
	if fields.DeviceStrict == nil {
		client.DeviceStrict = oldClient.DeviceStrict
	}
	if fields.UploadMbps == nil {
		client.UploadMbps = oldClient.UploadMbps
	}
	if fields.DownloadMbps == nil {
		client.DownloadMbps = oldClient.DownloadMbps
	}
	if fields.IPs == nil {
		client.IPLimit = oldClient.IPLimit
	}
	if fields.Connections == nil {
		client.ConnectionLimit = oldClient.ConnectionLimit
	}
	if fillOmitted {
		// These are the columns GetAll leaves out of the client list. A bulk edit
		// posts list rows back, so any of them not restored here is saved as zero.
		client.Links = oldClient.Links
		client.Config = oldClient.Config
		client.DelayStart = oldClient.DelayStart
		client.AutoReset = oldClient.AutoReset
		client.ResetMonthDay = oldClient.ResetMonthDay
		client.ResetDays = oldClient.ResetDays
		client.NextReset = oldClient.NextReset
		// The list also goes stale: zero counters are no reset request here, and
		// an expiry the one-minute job has set since must not be lost. The bulk
		// dialog can move an expiry but not remove one.
		client.Up = oldClient.Up
		client.Down = oldClient.Down
		if client.Expiry == 0 {
			client.Expiry = oldClient.Expiry
		}
	} else if err := setConfigIdentity(client, oldClient.Config); err != nil {
		return nil, err
	}
	err = json.Unmarshal(oldClient.Inbounds, &oldInboundIds)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(client.Inbounds, &newInboundIds)
	if err != nil {
		return nil, err
	}

	// Check client.Config changes
	if !bytes.Equal(oldClient.Config, client.Config) ||
		oldClient.Name != client.Name ||
		oldClient.Enable != client.Enable {
		return common.UnionUintArray(oldInboundIds, newInboundIds), nil
	}

	// Check client.Inbounds changes
	diffInbounds := common.DiffUintArray(oldInboundIds, newInboundIds)

	return diffInbounds, nil
}

func readClientLimits(tx *gorm.DB) (map[string]manager.ClientLimit, error) {
	var clients []model.Client
	if err := tx.Select("id", "created_at", "name", "ip_limit", "connection_limit", "upload_mbps", "download_mbps").
		Where("ip_limit > 0 OR connection_limit > 0 OR upload_mbps > 0 OR download_mbps > 0").Find(&clients).Error; err != nil {
		return nil, err
	}
	policies, err := loadIPPolicies(tx, clients)
	if err != nil {
		return nil, err
	}
	limits := make(map[string]manager.ClientLimit, len(clients))
	for _, client := range clients {
		limits[client.Name] = manager.ClientLimit{Policy: policies[client.Id], IPs: client.IPLimit, Connections: client.ConnectionLimit, Upload: client.UploadMbps, Download: client.DownloadMbps}
	}
	return limits, nil
}
