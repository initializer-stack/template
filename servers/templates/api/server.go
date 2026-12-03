// Package api 는 HTTP: Huma 오퍼레이션 · 요청 · 응답 타입 · 오류 변환. openapi 문서도 여기서 나온다 (main.go 의 gen).
package api

import (
	"encoding/json"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// 본문 상한 (notes 와 같게). 넘으면 400
const maxBody = 256_000

// New 는 HTTP 핸들러와 그 문서(huma.API 의 OpenAPI)를 만든다. DB 에 붙지 않는다 (gen 이 DB 없이 문서만 쓴다)
func New() (http.Handler, huma.API) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("templates", "0.0.0")
	// 문서 · 스키마는 서버가 내주지 않고 pnpm gen 이 파일로 쓴다. 응답에 $schema · Link 를 넣는 기본 훅도 뺀다
	config.OpenAPIPath, config.DocsPath, config.SchemasPath, config.CreateHooks = "", "", "", nil
	api := humago.New(mux, config)
	api.UseMiddleware(jsonOnly(api))
	registerTemplates(api)
	// 본문의 모르는 필드는 받고 버린다 (struct 에 없으니 빠진다). Huma 는 struct 스키마마다 additionalProperties: false 로 거절하니 비운다.
	// true 로 적지 않는 것은 문서에서 클라이언트 타입에 [key: string]: unknown 이 붙기 때문 (비우면 tags 문서처럼 적지 않는다)
	for _, s := range api.OpenAPI().Components.Schemas.Map() {
		s.AdditionalProperties = nil
	}

	// 오퍼레이션이 없는 요청도 { "error" }: 경로는 있고 메서드가 없으면 405, 그 밖은 404.
	// ServeMux 는 메서드가 붙은 패턴(Huma 의 "GET /api/templates")을 메서드 없는 같은 경로보다 먼저 고른다
	for path := range api.OpenAPI().Paths {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return mux, api
}

// Huma 는 검증용 map 과 저장용 구조체를 따로 읽는다. 두 번 모두 요청 스키마에 있는 키만 넘긴다.
type jsonBodyAPI struct {
	huma.API
	schema *huma.Schema
}

func (a jsonBodyAPI) Unmarshal(contentType string, data []byte, v any) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || raw == nil {
		return a.API.Unmarshal(contentType, data, v)
	}
	for k := range raw {
		if _, known := a.schema.Properties[k]; !known {
			delete(raw, k)
		}
	}
	filtered, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return a.API.Unmarshal(contentType, filtered, v)
}
