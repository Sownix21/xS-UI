package sub

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"github.com/Sownix21/xS-UI/util"
)

type SubService struct {
	scores map[string]int
	service.SettingService
	LinkService
}

func (s *SubService) GetSubs(subId string) (*string, []string, error) {
	return s.getSubs(subId, nil)
}

func (s *SubService) getSubs(subId string, transform func([]string) []string, scope ...string) (*string, []string, error) {
	client, err := s.getClientBySubId(subId)
	if err != nil {
		return nil, nil, err
	}

	clientInfo := ""
	subShowInfo, _ := s.SettingService.GetSubShowInfo()
	if subShowInfo {
		clientInfo = s.getClientInfo(client)
	}

	links, err := s.subscriptionLinks(client)
	if err != nil {
		return nil, nil, err
	}
	linksArray := s.LinkService.GetLinks(&links, "all", clientInfo)
	linksArray = slices.DeleteFunc(linksArray, func(link string) bool { return strings.HasPrefix(strings.ToLower(link), "tg://") })
	if len(scope) > 0 {
		linksArray = slices.DeleteFunc(linksArray, func(link string) bool {
			scheme, _, _ := strings.Cut(link, ":")
			return !protocolAllowed(scope, strings.ToLower(scheme))
		})
	}
	if transform != nil {
		linksArray = transform(linksArray)
	}
	result := strings.Join(linksArray, "\n")

	headers := s.getClientHeaders(client)

	subEncode, _ := s.SettingService.GetSubEncode()
	if subEncode {
		result = base64.StdEncoding.EncodeToString([]byte(result))
	}

	return &result, headers, nil
}

// Refresh stored local links using the current advertised host. Keep external
// links in their original positions and suppress disabled inbounds.
func (s *SubService) subscriptionLinks(client *model.Client) (json.RawMessage, error) {
	var links []Link
	if err := json.Unmarshal(client.Links, &links); err != nil {
		return client.Links, nil
	}
	tags := make(map[string]bool)
	for _, link := range links {
		if link.Type == "local" {
			tags[link.Remark] = true
		}
	}
	if len(tags) == 0 {
		return client.Links, nil
	}
	var inbounds []model.Inbound
	if err := database.GetDB().Preload("Tls").Where("tag IN ?", slices.Collect(maps.Keys(tags))).Find(&inbounds).Error; err != nil {
		return nil, err
	}
	domain, err := s.GetWebDomain()
	if err != nil {
		return nil, err
	}
	remark := nodeRemark(&s.SettingService, client)
	types := map[string]string{}
	replacements := make(map[string][]string)
	for _, inbound := range inbounds {
		types[inbound.Tag] = inbound.Type
		if !inbound.Enable {
			replacements[inbound.Tag] = nil
			continue
		}
		host := domain
		if host == "" {
			if inbound.Type != "naive" {
				continue
			}
			var outbound struct {
				Server string `json:"server"`
			}
			if json.Unmarshal(inbound.OutJson, &outbound) != nil || outbound.Server == "" {
				continue
			}
			host = outbound.Server
		}
		if generated := util.LinkGenerator(client.Config, &inbound, host, remark); len(generated) != 0 {
			replacements[inbound.Tag] = generated
		}
	}
	result := make([]Link, 0, len(links))
	for _, link := range links {
		generated, replace := replacements[link.Remark]
		if link.Type != "local" || !replace {
			result = append(result, link)
			continue
		}
		for _, uri := range generated {
			result = append(result, Link{Type: "local", Remark: link.Remark, Uri: uri})
		}
		replacements[link.Remark] = nil
	}
	naming{patterns: s.NodeNames(), client: client}.links(result, types)
	if len(s.scores) > 1 {
		owners := make([]string, len(result))
		for i, l := range result {
			if l.Type == "local" {
				owners[i] = l.Remark
			}
		}
		result = reorder(result, rankedOrder(owners, s.scores))
	}
	return json.Marshal(result)
}

func (j *SubService) getClientBySubId(subId string) (*model.Client, error) {
	db := database.GetDB()
	client := &model.Client{}
	q := db.Where("enable = true")
	if token, ok := strings.CutPrefix(subId, "/t/"); ok {
		if token == "" {
			return nil, fmt.Errorf("missing token")
		}
		q = q.Where("subscription_token = ?", token)
	} else {
		q = q.Where("legacy_link_disabled = false AND name = ?", subId)
	}
	err := q.First(client).Error
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (s *SubService) getClientHeaders(client *model.Client) []string {
	updateInterval, _ := s.SettingService.GetSubUpdates()
	return util.GetHeaders(client, updateInterval)
}

func (s *SubService) getClientInfo(c *model.Client) string {
	now := time.Now().Unix()

	var result []string
	if vol := c.Volume - (c.Up + c.Down); vol > 0 {
		result = append(result, fmt.Sprintf("%s%s", s.formatTraffic(vol), "📊"))
	}
	if c.Expiry > 0 {
		result = append(result, fmt.Sprintf("%d%s⏳", (c.Expiry-now)/86400, "Days"))
	}
	if len(result) > 0 {
		return " " + strings.Join(result, " ")
	} else {
		return " ♾"
	}
}

func (s *SubService) formatTraffic(trafficBytes int64) string {
	if trafficBytes < 1024 {
		return fmt.Sprintf("%.2fB", float64(trafficBytes)/float64(1))
	} else if trafficBytes < (1024 * 1024) {
		return fmt.Sprintf("%.2fKB", float64(trafficBytes)/float64(1024))
	} else if trafficBytes < (1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fMB", float64(trafficBytes)/float64(1024*1024))
	} else if trafficBytes < (1024 * 1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fGB", float64(trafficBytes)/float64(1024*1024*1024))
	} else if trafficBytes < (1024 * 1024 * 1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fTB", float64(trafficBytes)/float64(1024*1024*1024*1024))
	} else {
		return fmt.Sprintf("%.2fEB", float64(trafficBytes)/float64(1024*1024*1024*1024*1024))
	}
}
