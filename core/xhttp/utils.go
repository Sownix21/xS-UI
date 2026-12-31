// Adapted for xS-UI from sing-box-extended. See NOTICE.md for attribution.
package xhttp

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
)

func GenerateSessionID(options *V2RayXHTTPBaseOptions) string {
	length := options.SessionIDLength.Rand()
	table := options.SessionIDTable
	if predefined, ok := V2RayXHTTPPredefinedSessionIDTable[table]; ok {
		table = predefined
	}
	if table != "" && length > 0 {
		id := make([]byte, length)
		for i := range id {
			v, err := rand.Int(rand.Reader, big.NewInt(int64(len(table))))
			if err != nil {
				return rand.Text()
			}
			id[i] = table[v.Int64()]
		}
		return string(id)
	}
	return rand.Text()
}

func FillStreamRequest(request *http.Request, sessionId string, seqStr string, options *V2RayXHTTPBaseOptions) {
	request.Header = options.GetRequestHeader()
	length := options.GetNormalizedXPaddingBytes().Rand()
	config := XPaddingConfig{Length: length}
	if options.XPaddingObfsMode {
		config.Placement = XPaddingPlacement{
			Placement: options.XPaddingPlacement,
			Key:       options.XPaddingKey,
			Header:    options.XPaddingHeader,
			RawURL:    request.URL.String(),
		}
		config.Method = PaddingMethod(options.XPaddingMethod)
	} else {
		config.Placement = XPaddingPlacement{
			Placement: PlacementQueryInHeader,
			Key:       "x_padding",
			Header:    "Referer",
			RawURL:    request.URL.String(),
		}
	}
	ApplyXPaddingToRequest(request, config)
	ApplyMetaToRequest(options, request, sessionId, "")
	if request.Body != nil && !options.NoGRPCHeader { // stream-up/one
		request.Header.Set("Content-Type", "application/grpc")
	}
}

func FillPacketRequest(request *http.Request, sessionId string, seqStr string, data []byte, options *V2RayXHTTPBaseOptions) error {
	dataPlacement := options.GetNormalizedUplinkDataPlacement()
	if dataPlacement == PlacementBody || dataPlacement == PlacementAuto {
		request.Header = options.GetRequestHeader()
		// RoundTrip can finish before the transport releases the request body.
		// The upload loop reuses its read buffer for the next sequence.
		data = bytes.Clone(data)
		request.Body = io.NopCloser(bytes.NewReader(data))
		request.ContentLength = int64(len(data))
		request.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(data)), nil
		}
	} else {
		switch dataPlacement {
		case PlacementHeader:
			request.Header = GetRequestHeaderWithPayload(data, options)
		case PlacementCookie:
			request.Header = options.GetRequestHeader()
			for _, cookie := range GetRequestCookiesWithPayload(data, options) {
				request.AddCookie(cookie)
			}
		}
	}
	length := options.GetNormalizedXPaddingBytes().Rand()
	config := XPaddingConfig{Length: length}
	if options.XPaddingObfsMode {
		config.Placement = XPaddingPlacement{
			Placement: options.XPaddingPlacement,
			Key:       options.XPaddingKey,
			Header:    options.XPaddingHeader,
			RawURL:    request.URL.String(),
		}
		config.Method = PaddingMethod(options.XPaddingMethod)
	} else {
		config.Placement = XPaddingPlacement{
			Placement: PlacementQueryInHeader,
			Key:       "x_padding",
			Header:    "Referer",
			RawURL:    request.URL.String(),
		}
	}
	ApplyXPaddingToRequest(request, config)
	ApplyMetaToRequest(options, request, sessionId, seqStr)
	return nil
}

func WriteResponseHeader(writer http.ResponseWriter, requestMethod string, requestHeader http.Header, options *V2RayXHTTPOptions) {
	// CORS headers for the browser dialer
	if origin := requestHeader.Get("Origin"); origin == "" {
		writer.Header().Set("Access-Control-Allow-Origin", "*")
	} else {
		// Chrome says: The value of the 'Access-Control-Allow-Origin' header in the response must not be the wildcard '*' when the request's credentials mode is 'include'.
		writer.Header().Set("Access-Control-Allow-Origin", origin)
	}
	if options.GetNormalizedSessionPlacement() == PlacementCookie ||
		options.GetNormalizedSeqPlacement() == PlacementCookie ||
		options.XPaddingPlacement == PlacementCookie ||
		options.GetNormalizedUplinkDataPlacement() == PlacementCookie {
		writer.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	if requestMethod == "OPTIONS" {
		requestedMethod := requestHeader.Get("Access-Control-Request-Method")
		if requestedMethod != "" {
			writer.Header().Set("Access-Control-Allow-Methods", requestedMethod)
		} else {
			writer.Header().Set("Access-Control-Allow-Methods", "*")
		}
		requestedHeaders := requestHeader.Get("Access-Control-Request-Headers")
		if requestedHeaders == "" {
			writer.Header().Set("Access-Control-Allow-Headers", "*")
		} else {
			writer.Header().Set("Access-Control-Allow-Headers", requestedHeaders)
		}
	}
}

func GetRequestHeader(options *V2RayXHTTPBaseOptions) http.Header {
	header := http.Header{}
	for k, v := range options.Headers {
		header.Add(k, v)
	}

	return header
}

func GetRequestHeaderWithPayload(payload []byte, options *V2RayXHTTPBaseOptions) http.Header {
	header := GetRequestHeader(options)
	key := options.UplinkDataKey
	encodedData := base64.RawURLEncoding.EncodeToString(payload)
	for i := 0; len(encodedData) > 0; i++ {
		chunkSize := min(options.GetNormalizedUplinkChunkSize().Rand(), len(encodedData))
		chunk := encodedData[:chunkSize]
		encodedData = encodedData[chunkSize:]
		headerKey := fmt.Sprintf("%s-%d", key, i)
		header.Set(headerKey, chunk)
	}

	return header
}

func GetRequestCookiesWithPayload(payload []byte, options *V2RayXHTTPBaseOptions) []*http.Cookie {
	cookies := []*http.Cookie{}
	key := options.UplinkDataKey
	encodedData := base64.RawURLEncoding.EncodeToString(payload)
	for i := 0; len(encodedData) > 0; i++ {
		chunkSize := min(options.GetNormalizedUplinkChunkSize().Rand(), len(encodedData))
		chunk := encodedData[:chunkSize]
		encodedData = encodedData[chunkSize:]
		cookieName := fmt.Sprintf("%s_%d", key, i)
		cookies = append(cookies, &http.Cookie{Name: cookieName, Value: chunk})
	}
	return cookies
}

func ExtractMetaFromRequest(options *V2RayXHTTPOptions, req *http.Request, path string) (sessionId string, seqStr string) {
	sessionPlacement := options.GetNormalizedSessionPlacement()
	seqPlacement := options.GetNormalizedSeqPlacement()
	sessionKey := options.GetNormalizedSessionKey()
	seqKey := options.GetNormalizedSeqKey()
	var subpath []string
	pathPart := 0
	if sessionPlacement == PlacementPath || seqPlacement == PlacementPath {
		subpath = strings.Split(req.URL.Path[len(path):], "/")
	}
	switch sessionPlacement {
	case PlacementPath:
		if len(subpath) > pathPart {
			sessionId = subpath[pathPart]
			pathPart += 1
		}
	case PlacementQuery:
		sessionId = req.URL.Query().Get(sessionKey)
	case PlacementHeader:
		sessionId = req.Header.Get(sessionKey)
	case PlacementCookie:
		if cookie, e := req.Cookie(sessionKey); e == nil {
			sessionId = cookie.Value
		}
	}
	switch seqPlacement {
	case PlacementPath:
		if len(subpath) > pathPart {
			seqStr = subpath[pathPart]
			pathPart += 1
		}
	case PlacementQuery:
		seqStr = req.URL.Query().Get(seqKey)
	case PlacementHeader:
		seqStr = req.Header.Get(seqKey)
	case PlacementCookie:
		if cookie, e := req.Cookie(seqKey); e == nil {
			seqStr = cookie.Value
		}
	}
	return sessionId, seqStr
}

func ApplyMetaToRequest(options *V2RayXHTTPBaseOptions, req *http.Request, sessionId string, seqStr string) {
	sessionPlacement := options.GetNormalizedSessionPlacement()
	seqPlacement := options.GetNormalizedSeqPlacement()
	sessionKey := options.GetNormalizedSessionKey()
	seqKey := options.GetNormalizedSeqKey()
	if sessionId != "" {
		switch sessionPlacement {
		case PlacementPath:
			req.URL.Path = appendToPath(req.URL.Path, sessionId)
		case PlacementQuery:
			q := req.URL.Query()
			q.Set(sessionKey, sessionId)
			req.URL.RawQuery = q.Encode()
		case PlacementHeader:
			req.Header.Set(sessionKey, sessionId)
		case PlacementCookie:
			req.AddCookie(&http.Cookie{Name: sessionKey, Value: sessionId})
		}
	}
	if seqStr != "" {
		switch seqPlacement {
		case PlacementPath:
			req.URL.Path = appendToPath(req.URL.Path, seqStr)
		case PlacementQuery:
			q := req.URL.Query()
			q.Set(seqKey, seqStr)
			req.URL.RawQuery = q.Encode()
		case PlacementHeader:
			req.Header.Set(seqKey, seqStr)
		case PlacementCookie:
			req.AddCookie(&http.Cookie{Name: seqKey, Value: seqStr})
		}
	}
}

func appendToPath(path, value string) string {
	if strings.HasSuffix(path, "/") {
		return path + value
	}
	return path + "/" + value
}
