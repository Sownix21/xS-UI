package service

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/database/model"
)

type testPaymentTransport func(*http.Request) string

func (f testPaymentTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(f(r))), Header: http.Header{}}, nil
}

func TestPaymentProviders(t *testing.T) {
	old := providerHTTP
	defer func() { providerHTTP = old }()
	for _, method := range webMethods {
		t.Run(method, func(t *testing.T) {
			i := model.Invoice{ID: "test-1234", Method: method, Amount: 300, Units: 125, Callback: "private", CreatedAt: 100, Expires: 200, Address: "receiver", TxHash: strings.Repeat("0", 64)}
			g := Gateway{Enabled: true, Key: "fixture", Merchant: "merchant", Address: "receiver", Rate: 240}
			p := PaymentConfig{Gateways: map[string]Gateway{method: g}, Base: "https://shop.example/sub/"}
			order := orderNumber(i)
			if method == "kartik" {
				i.Amount = 3000
				g.Key = "kartik_live_fixture"
				p.Gateways[method] = g
			}
			inputs := url.Values{"Authority": {"42"}, "Status": {"OK"}, "trackId": {"42"}, "trans_id": {"42"}, "order_id": {order}, "transid": {"42"}, "token": {"42"}, "payment_status": {"OK"}, "ref_num": {"42"}, "status": {"1"}, "id_get": {"42"}, "payment_id": {"987"}}
			responses := map[string][2]string{
				"kartik":      {`{"payment":{"id":"42","status":"pending","orderId":"test-1234","test":false,"priceToman":3000,"amountToman":3142,"expiresAt":"2099-01-01T00:00:00Z","payUrl":"https://panel.kartik.club/p/abc"}}`, `{"verified":true,"alreadyVerified":false,"payment":{"id":"42","orderId":"test-1234","priceToman":3000,"amountToman":3142,"status":"paid"}}`},
				"zarinpal":    {`{"data":{"authority":"42","code":100}}`, `{"data":{"code":100,"ref_id":13}}`},
				"zibal":       {`{"trackId":42,"result":100}`, `{"amount":3000,"orderId":"` + order + `","result":100}`},
				"nextpay":     {`{"trans_id":"42","code":-1}`, `{"code":0}`},
				"aqaye":       {`{"transid":"42","status":"success"}`, `{"status":"success"}`},
				"vandar":      {`{"token":"42","status":1}`, `{"status":1,"amount":3000}`},
				"paystar":     {`{"status":1,"data":{"ref_num":"42","token":"ok"}}`, `{"status":1}`},
				"bitpay":      {`42`, `{"status":1,"amount":3000,"factorId":"` + order + `"}`},
				"nowpayments": {`{"id":42,"invoice_url":"https://nowpayments.io/payment/42"}`, `{"payment_status":"finished","invoice_id":42,"payment_id":987,"price_currency":"usd","price_amount":1.25,"order_id":"test-1234"}`},
				"plisio":      {`{"data":{"txn_id":"42","invoice_url":"https://plisio.net/invoice/42"}}`, `{"data":{"status":"completed","txn_id":"42","order_number":"test-1234","source_amount":"1.250","source_currency":"USD"}}`},
				"trx":         {"", fmt.Sprintf(`{"hash":"%s","timestamp":150000,"confirmed":true,"contractRet":"SUCCESS","contractType":1,"contractData":{"amount":125,"to_address":"receiver"}}`, i.TxHash)},
				"ton":         {"", `{"transactions":[{"now":150,"account":"receiver","hash":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=","in_msg":{"bounced":false,"destination":"receiver","value":"125"},"description":{"aborted":false}}]}`},
			}
			pair, ok := responses[method]
			if !ok {
				t.Fatal("missing fixtures")
			}
			response := pair[0]
			providerHTTP = &http.Client{Transport: testPaymentTransport(func(r *http.Request) string {
				if r.URL.Scheme != "https" {
					t.Fatal("insecure transport")
				}
				return response
			})}
			if response != "" {
				ref, link, e := createPayment(&i, p)
				if e != nil || ref != "42" || link == "" {
					t.Fatalf("invoice %s %v", ref, e)
				}
				i.ProviderRef = ref
			}
			response = "{}"
			if _, e := checkPayment(i, g, inputs); e == nil {
				t.Fatal("missing status accepted")
			}
			response = pair[1]
			if _, e := checkPayment(i, g, inputs); e != nil {
				t.Fatal(e)
			}
			if method == "kartik" || method == "trx" || method == "ton" || method == "plisio" || method == "nowpayments" {
				i.Units++
				if _, e := checkPayment(i, g, inputs); e == nil {
					t.Fatal("underpayment accepted")
				}
			}
		})
	}
}

func TestPaymentStrictRates(t *testing.T) {
	if checkoutHost("https://plisio.net.fake.invalid/", "plisio.net") || checkoutHost("http://plisio.net", "plisio.net") {
		t.Fatal("accepted untrusted URL")
	}
	if n, e := scaled(100, 100, 3); e != nil || n != 3334 {
		t.Fatal("round up")
	}
	if _, e := scaled(1e11, 1e9, 1); e == nil {
		t.Fatal("overflow")
	}
	if _, e := decodeReceipt("YWJj"); e == nil {
		t.Fatal("not an image")
	}
	i := model.Invoice{Amount: 1, Method: "ton", CreatedAt: time.Now().Unix()}
	if prepareExternal(&i, PaymentConfig{}) == nil {
		t.Fatal("disabled gateway")
	}
}
