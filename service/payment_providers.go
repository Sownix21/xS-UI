package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
)

type fields map[string]any

func (f fields) str(key string) string {
	switch x := f[key].(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	}
	return ""
}
func (f fields) obj(key string) fields { m, _ := f[key].(map[string]any); return m }
func (f fields) first(key string) fields {
	arr, _ := f[key].([]any)
	if len(arr) == 0 {
		return nil
	}
	m, _ := arr[0].(map[string]any)
	return m
}
func (f fields) amount(key string, expected int64) bool {
	n, e := strconv.ParseInt(f.str(key), 10, 64)
	return e == nil && n == expected
}
func (f fields) usd(key string, cents int64) bool {
	s := f.str(key)
	if !regexp.MustCompile("^[0-9]{1,16}([.][0-9]{1,10})?$").MatchString(s) {
		return false
	}
	n, ok := new(big.Rat).SetString(s)
	return ok && n.Cmp(big.NewRat(cents, 100)) == 0
}

var providerHTTP = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Fixed endpoints only. Never return provider errors containing credentials,
// URL parameters or buyer information to the caller.
func provider(endpoint string, body any, headers map[string]string) fields {
	var buf bytes.Buffer
	method := "GET"
	mime := "application/json"
	if body != nil {
		method = "POST"
		if v, ok := body.(url.Values); ok {
			mime = "application/x-www-form-urlencoded"
			buf.WriteString(v.Encode())
		} else if json.NewEncoder(&buf).Encode(body) != nil {
			return nil
		}
	}
	req, e := http.NewRequest(method, endpoint, &buf)
	if e != nil {
		return nil
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", mime)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, e := providerHTTP.Do(req)
	if e != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil
	}
	var result any
	dec := json.NewDecoder(io.LimitReader(resp.Body, 1<<20))
	dec.UseNumber()
	if dec.Decode(&result) != nil {
		return nil
	}
	if m, ok := result.(map[string]any); ok {
		return m
	}
	return fields{"raw": result}
}

func signPaystar(secret string, args ...string) string {
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write([]byte(strings.Join(args, "#")))
	return hex.EncodeToString(mac.Sum(nil))
}

const (
	zarin   = "https://payment.zarinpal.com/pg/v4/payment/"
	zibal   = "https://gateway.zibal.ir/"
	nextpay = "https://nextpay.org/nx/gateway/"
	aqaye   = "https://panel.aqayepardakht.ir/"
	vandar  = "https://ipg.vandar.io/"
	paystar = "https://core.paystar.ir/api/pardakht/"
	bitpay  = "https://bitpay.ir/payment/"
	nowpay  = "https://api.nowpayments.io/v1/"
	plisio  = "https://api.plisio.net/api/v1/"
)

func decimal(n int64) string { return strconv.FormatInt(n, 10) }
func orderNumber(i model.Invoice) string {
	// Some acquirers accept numeric order numbers only.
	n, _ := new(big.Int).SetString(hex.EncodeToString([]byte(i.ID)), 16)
	return decimal(n.Mod(n, big.NewInt(9e15)).Int64() + 1)
}
func checkoutHost(raw, domain string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.User == nil && u.Port() == "" && (u.Hostname() == domain || strings.HasSuffix(u.Hostname(), "."+domain))
}

const kartikPayments = "https://panel.kartik.club/api/web/v1/payments"

var kartikID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,100}$")

func createPayment(invoice *model.Invoice, p PaymentConfig) (string, string, error) {
	i := *invoice
	g := p.Gateways[i.Method]
	key := g.Key
	back := strings.TrimRight(p.Base, "/") + "/pay/callback/" + i.Callback
	rial := i.Amount * 10
	order := orderNumber(i)
	usd := fmt.Sprintf("%d.%02d", i.Units/100, i.Units%100)
	var r fields
	var ref, link string
	switch i.Method {
	case "kartik":
		if !strings.HasPrefix(key, "kartik_live_") || i.Amount < 1000 || i.Amount > 100000000 {
			return "", "", errCheckout
		}
		r = provider(kartikPayments, fields{"orderId": i.ID, "amountToman": i.Amount, "callbackUrl": back}, map[string]string{"Authorization": "Bearer " + key}).obj("payment")
		expires, e := time.Parse(time.RFC3339, r.str("expiresAt"))
		payable, err := strconv.ParseInt(r.str("amountToman"), 10, 64)
		u, badURL := url.Parse(r.str("payUrl"))
		if e != nil || expires.Unix() <= time.Now().Unix() || err != nil || payable < i.Amount || r["test"] != false ||
			r.str("orderId") != i.ID || !r.amount("priceToman", i.Amount) || r.str("status") != "pending" || !kartikID.MatchString(r.str("id")) ||
			badURL != nil || u.Scheme != "https" || u.Host != "panel.kartik.club" || u.User != nil || !strings.HasPrefix(u.Path, "/p/") {
			return "", "", errCheckout
		}
		// The provider reserves a unique amount for its own payment window.
		// Fulfillment and wallet credit use the original order price.
		invoice.Units, invoice.Expires = payable, expires.Unix()
		return r.str("id"), u.String(), nil
	case "zarinpal":
		r = provider(zarin+"request.json", fields{"merchant_id": key, "amount": rial, "currency": "IRR", "description": "Subscription " + order, "callback_url": back}, nil).obj("data")
		if r.str("code") == "100" {
			ref = r.str("authority")
			link = "https://www.zarinpal.com/pg/StartPay/" + url.PathEscape(ref)
		}
	case "zibal":
		r = provider(zibal+"v1/request", fields{"merchant": key, "amount": rial, "callbackUrl": back, "orderId": order}, nil)
		if r.str("result") == "100" {
			ref = r.str("trackId")
			link = zibal + "start/" + url.PathEscape(ref)
		}
	case "nextpay":
		r = provider(nextpay+"token", url.Values{"api_key": {key}, "order_id": {order}, "amount": {decimal(i.Amount)}, "currency": {"IRT"}, "callback_uri": {back}}, nil)
		if r.str("code") == "-1" {
			ref = r.str("trans_id")
			link = nextpay + "payment/" + url.PathEscape(ref)
		}
	case "aqaye":
		r = provider(aqaye+"api/v2/create", fields{"pin": key, "amount": i.Amount, "callback": back, "invoice_id": order}, nil)
		if r.str("status") == "success" {
			ref = r.str("transid")
			link = aqaye + "startpay/" + url.PathEscape(ref)
		}
	case "vandar":
		r = provider(vandar+"api/v3/send", fields{"api_key": key, "amount": rial, "callback_url": back, "factorNumber": order}, nil)
		if r.str("status") == "1" {
			ref = r.str("token")
			link = vandar + "v3/" + url.PathEscape(ref)
		}
	case "paystar":
		r = provider(paystar+"create/", fields{"amount": rial, "order_id": order, "callback": back, "sign": signPaystar(key, decimal(rial), order, back)}, map[string]string{"Authorization": "Bearer " + g.Merchant})
		if r.str("status") == "1" {
			ref = r.obj("data").str("ref_num")
			link = r.obj("data").str("token")
		}
	case "bitpay":
		r = provider(bitpay+"gateway-send", url.Values{"api": {key}, "amount": {decimal(rial)}, "redirect": {back}, "factorId": {order}}, nil)
		if id, err := strconv.ParseUint(r.str("raw"), 10, 64); err == nil && id > 0 {
			ref = r.str("raw")
			link = bitpay + "gateway-" + ref + "-get"
		}
	case "nowpayments":
		r = provider(nowpay+"invoice", fields{"price_amount": json.Number(usd), "price_currency": "usd", "order_id": i.ID, "success_url": back, "ipn_callback_url": back}, map[string]string{"x-api-key": key})
		if checkoutHost(r.str("invoice_url"), "nowpayments.io") {
			ref = r.str("id")
			link = r.str("invoice_url")
		}
	case "plisio":
		q := url.Values{"api_key": {key}, "order_number": {i.ID}, "order_name": {"Subscription"}, "source_currency": {"USD"}, "source_amount": {usd}, "success_url": {back}, "callback_url": {back}}
		r = provider(plisio+"invoices/new?"+q.Encode(), nil, nil).obj("data")
		if checkoutHost(r.str("invoice_url"), "plisio.net") {
			ref = r.str("txn_id")
			link = r.str("invoice_url")
		}
	}
	if ref == "" || link == "" {
		return "", "", errCheckout
	}
	return ref, link, nil
}

// Verify the immutable provider reference against the merchant account.
// Browser return fields are never evidence of receipt.
func checkPayment(i model.Invoice, g Gateway, f url.Values) (string, error) {
	ref := i.ProviderRef
	key := g.Key
	rial := i.Amount * 10
	order := orderNumber(i)
	if i.Method == "trx" || i.Method == "ton" {
		return checkChain(i, g)
	}
	if ref == "" {
		return "", errCheckout
	}
	var r fields
	ok := false
	switch i.Method {
	case "kartik":
		if !strings.HasPrefix(key, "kartik_live_") || !kartikID.MatchString(ref) || i.Units < i.Amount {
			break
		}
		r = provider(kartikPayments+"/"+ref+"/verify", fields{"orderId": i.ID, "amountToman": i.Amount}, map[string]string{"Authorization": "Bearer " + key})
		p := r.obj("payment")
		if p.str("id") != ref || p.str("orderId") != i.ID || !p.amount("priceToman", i.Amount) || !p.amount("amountToman", i.Units) || p["test"] == true {
			break
		}
		if r["verified"] == false && (p.str("status") == "expired" || p.str("status") == "canceled") {
			database.GetDB().Model(&model.Invoice{}).Where("id=? AND state='open'", i.ID).Update("state", "expired")
		}
		ok = r["verified"] == true && r["alreadyVerified"] == false && p.str("status") == "paid"
	case "zarinpal":
		if f != nil && (f.Get("Authority") != ref || f.Get("Status") != "OK") {
			break
		}
		r = provider(zarin+"verify.json", fields{"merchant_id": key, "authority": ref, "amount": rial}, nil).obj("data")
		ok = (r.str("code") == "100" || r.str("code") == "101") && r.str("ref_id") != ""
	case "zibal":
		if f != nil && (f.Get("trackId") != ref) {
			break
		}
		r = provider(zibal+"v1/verify", fields{"merchant": key, "trackId": json.Number(ref)}, nil)
		ok = (r.str("result") == "100" || r.str("result") == "201") && r.amount("amount", rial) && r.str("orderId") == order
	case "nextpay":
		if f != nil && (f.Get("trans_id") != ref || f.Get("order_id") != order) {
			break
		}
		r = provider(nextpay+"verify", url.Values{"api_key": {key}, "order_id": {order}, "trans_id": {ref}, "amount": {decimal(i.Amount)}, "currency": {"IRT"}}, nil)
		ok = r.str("code") == "0"
	case "aqaye":
		if f != nil && (f.Get("transid") != ref) {
			break
		}
		r = provider(aqaye+"api/v2/verify", fields{"pin": key, "amount": i.Amount, "transid": ref}, nil)
		ok = r.str("status") == "success"
	case "vandar":
		if f != nil && (f.Get("token") != ref || f.Get("payment_status") != "OK") {
			break
		}
		r = provider(vandar+"api/v3/verify", fields{"api_key": key, "token": ref}, nil)
		ok = r.str("status") == "1" && r.amount("amount", rial)
	case "paystar":
		sign := i.Verification
		if f != nil {
			if f.Get("ref_num") != ref || f.Get("order_id") != order || f.Get("status") != "1" {
				break
			}
			sign = signPaystar(key, decimal(rial), ref, f.Get("card_number"), f.Get("tracking_code"))
		}
		if sign == "" {
			break
		}
		r = provider(paystar+"verify/", fields{"amount": rial, "ref_num": ref, "sign": sign}, map[string]string{"Authorization": "Bearer " + g.Merchant})
		ok = r.str("status") == "1"
	case "bitpay":
		transaction := i.Verification
		if f != nil {
			if f.Get("id_get") != ref {
				break
			}
			transaction = f.Get("trans_id")
		}
		if transaction == "" {
			break
		}
		r = provider(bitpay+"gateway-result-second", url.Values{"api": {key}, "id_get": {ref}, "trans_id": {transaction}, "json": {"1"}}, nil)
		ok = r.str("status") == "1" && r.amount("amount", rial) && r.str("factorId") == order
	case "plisio":
		r = provider(plisio+"operations/"+url.PathEscape(ref)+"?api_key="+url.QueryEscape(key), nil, nil).obj("data")
		ok = r.str("status") == "completed" && r.str("txn_id") == ref && r.str("order_number") == i.ID && strings.EqualFold(r.str("source_currency"), "USD") && r.usd("source_amount", i.Units)
	case "nowpayments":
		id := f.Get("payment_id")
		if id == "" {
			id = f.Get("NP_id")
		}
		if id == "" {
			id = i.TxHash
		}
		if !regexp.MustCompile("^[0-9]{1,24}$").MatchString(id) {
			break
		}
		r = provider(nowpay+"payment/"+id, nil, map[string]string{"x-api-key": key})
		if r.str("invoice_id") != ref || r.str("order_id") != i.ID || r.str("payment_id") != id || !strings.EqualFold(r.str("price_currency"), "USD") || !r.usd("price_amount", i.Units) {
			break
		}
		if r.str("payment_status") != "finished" {
			database.GetDB().Model(&i).Where("state='open'").Update("tx_hash", id)
			break
		}
		ok = true
	}
	if !ok {
		return "", errCheckout
	}
	return ref, nil
}

func checkChain(i model.Invoice, g Gateway) (string, error) {
	if len(i.TxHash) != 64 || i.Address != g.Address {
		return "", errCheckout
	}
	hash, e := hex.DecodeString(i.TxHash)
	if e != nil {
		return "", errCheckout
	}
	var timestamp int64
	if i.Method == "trx" {
		h := map[string]string{}
		if g.Key != "" {
			h["TRON-PRO-API-KEY"] = g.Key
		}
		r := provider("https://apilist.tronscanapi.com/api/transaction-info?hash="+i.TxHash, nil, h)
		data := r.obj("contractData")
		if !strings.EqualFold(r.str("hash"), i.TxHash) || r["confirmed"] != true || r.str("contractRet") != "SUCCESS" || r.str("contractType") != "1" || data.str("to_address") != i.Address || !data.amount("amount", i.Units) && !data.amount("amount_str", i.Units) {
			return "", errCheckout
		}
		timestamp, _ = strconv.ParseInt(r.str("timestamp"), 10, 64)
		timestamp /= 1000
	} else {
		h := map[string]string{}
		if g.Key != "" {
			h["X-API-Key"] = g.Key
		}
		b64 := base64.StdEncoding.EncodeToString(hash)
		r := provider("https://toncenter.com/api/v3/transactions?hash="+url.QueryEscape(b64)+"&account="+url.QueryEscape(i.Address), nil, h).first("transactions")
		msg := r.obj("in_msg")
		if r.str("hash") != b64 || !strings.EqualFold(r.str("account"), i.Address) || !strings.EqualFold(msg.str("destination"), i.Address) || msg["bounced"] != false || r.obj("description")["aborted"] != false || !msg.amount("value", i.Units) {
			return "", errCheckout
		}
		timestamp, _ = strconv.ParseInt(r.str("now"), 10, 64)
	}
	if timestamp < i.CreatedAt || timestamp > i.Expires {
		return "", errCheckout
	}
	return i.TxHash, nil
}
