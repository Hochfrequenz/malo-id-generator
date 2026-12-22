package main_test

import (
	"encoding/json"
	"github.com/corbym/gocrest/is"
	"github.com/corbym/gocrest/then"
	"github.com/hochfrequenz/malo-id-generator/cmd"
	"github.com/stretchr/testify/suite"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

type Suite struct {
	suite.Suite
}

type JsonResponse struct {
	Id string `json:"id"`
}

// SetupSuite sets up the tests
func (s *Suite) SetupSuite() {
}

func (s *Suite) AfterTest(_, _ string) {
}

func TestInit(t *testing.T) {
	suite.Run(t, new(Suite))
}

func performGetRequest(r http.Handler, path string) *httptest.ResponseRecorder {
	return performRequest(r, "GET", path, nil)
}

func performRequest(r http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(method, path, body)
	req.Host = "example.com" // browsers and MCP clients always send a Host header
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func (s *Suite) Test_Endpoint_Fails_Without_An_Environment_Variable() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "foobar") // set an unsupported value
	then.AssertThat(s.T(), err, is.Nil())
	router := main.NewRouter()
	response := performGetRequest(router, "/")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusNotImplemented))
	responseBody := response.Body.String()
	then.AssertThat(s.T(), strings.Contains(responseBody, "ID_TYPE_TO_GENERATE"), is.True())
}

func (s *Suite) Test_MaLo_Endpoint_Returns_Something_Like_A_MaLo() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "malo")
	then.AssertThat(s.T(), err, is.Nil())
	maloPattern := regexp.MustCompile(`<span class="malo-id">\d{10}</span><span class="checksum" [^>]+>\d</span>`)
	router := main.NewRouter()
	response := performGetRequest(router, "/")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	responseBody := response.Body.String()
	then.AssertThat(s.T(), maloPattern.MatchString(responseBody), is.True())
}

func (s *Suite) Test_MaLo_Json_Endpoint() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "malo")
	then.AssertThat(s.T(), err, is.Nil())
	router := main.NewRouter()
	response := performGetRequest(router, "/json")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	var jsonResponse JsonResponse
	err = json.NewDecoder(response.Body).Decode(&jsonResponse)
	then.AssertThat(s.T(), err, is.Nil())
	then.AssertThat(s.T(), len(jsonResponse.Id), is.EqualTo(11))
}

func (s *Suite) Test_NeLo_Endpoint_Returns_Something_Like_A_NeLo() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "nelo")
	then.AssertThat(s.T(), err, is.Nil())
	neloPattern := regexp.MustCompile(`<span class="nelo-id">E[A-Z\d]{9}</span><span class="checksum" [^>]+>\d</span>`)
	router := main.NewRouter()
	response := performGetRequest(router, "/")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	responseBody := response.Body.String()
	then.AssertThat(s.T(), neloPattern.MatchString(responseBody), is.True())
}

func (s *Suite) Test_NeLo_Json_Endpoint() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "nelo")
	then.AssertThat(s.T(), err, is.Nil())
	router := main.NewRouter()
	response := performGetRequest(router, "/json")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	var jsonResponse JsonResponse
	err = json.NewDecoder(response.Body).Decode(&jsonResponse)
	then.AssertThat(s.T(), err, is.Nil())
	then.AssertThat(s.T(), len(jsonResponse.Id), is.EqualTo(11))
	then.AssertThat(s.T(), jsonResponse.Id[0:1], is.EqualTo("E"))
}

func (s *Suite) Test_MeLo_Endpoint_Returns_Something_Like_A_MeLo() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "melo")
	then.AssertThat(s.T(), err, is.Nil())
	router := main.NewRouter()
	response := performGetRequest(router, "/")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	responseBody := response.Body.String()
	containsDe := strings.Contains(responseBody, `<span class="landesziffern" title="Landescode (ISO 3166-1)">DE</span>`)
	// the test could be better, but it's just a quick check
	then.AssertThat(s.T(), containsDe, is.True())
}

func (s *Suite) Test_MeLo_Json_Endpoint() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "melo")
	then.AssertThat(s.T(), err, is.Nil())
	router := main.NewRouter()
	response := performGetRequest(router, "/json")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	var jsonResponse JsonResponse
	err = json.NewDecoder(response.Body).Decode(&jsonResponse)
	then.AssertThat(s.T(), err, is.Nil())
	then.AssertThat(s.T(), len(jsonResponse.Id), is.EqualTo(33))
	then.AssertThat(s.T(), jsonResponse.Id[0:2], is.EqualTo("DE"))
}

func (s *Suite) Test_TRID_Endpoint_Returns_Something_Like_A_TRID() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "trid")
	then.AssertThat(s.T(), err, is.Nil())
	tridPattern := regexp.MustCompile(`<span class="tr-id">D[A-Z\d]{9}</span><span class="checksum" [^>]+>\d</span>`)
	router := main.NewRouter()
	response := performGetRequest(router, "/")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	responseBody := response.Body.String()
	then.AssertThat(s.T(), tridPattern.MatchString(responseBody), is.True())
}

func (s *Suite) Test_TR_Json_Endpoint() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "trid")
	then.AssertThat(s.T(), err, is.Nil())
	router := main.NewRouter()
	response := performGetRequest(router, "/json")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	var jsonResponse JsonResponse
	err = json.NewDecoder(response.Body).Decode(&jsonResponse)
	then.AssertThat(s.T(), err, is.Nil())
	then.AssertThat(s.T(), len(jsonResponse.Id), is.EqualTo(11))
	then.AssertThat(s.T(), jsonResponse.Id[0:1], is.EqualTo("D"))
}

func (s *Suite) Test_SRID_Endpoint_Returns_Something_Like_A_SRID() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "srid")
	then.AssertThat(s.T(), err, is.Nil())
	sridPattern := regexp.MustCompile(`<span class="sr-id">C[A-Z\d]{9}</span><span class="checksum" [^>]+>\d</span>`)
	router := main.NewRouter()
	response := performGetRequest(router, "/")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	responseBody := response.Body.String()
	then.AssertThat(s.T(), sridPattern.MatchString(responseBody), is.True())
}

func (s *Suite) Test_SR_Json_Endpoint() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "srid")
	then.AssertThat(s.T(), err, is.Nil())
	router := main.NewRouter()
	response := performGetRequest(router, "/json")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	var jsonResponse JsonResponse
	err = json.NewDecoder(response.Body).Decode(&jsonResponse)
	then.AssertThat(s.T(), err, is.Nil())
	then.AssertThat(s.T(), len(jsonResponse.Id), is.EqualTo(11))
	then.AssertThat(s.T(), jsonResponse.Id[0:1], is.EqualTo("C"))
}
func (s *Suite) Test_LoBueId_Endpoint_Returns_Something_Like_A_LoBueId() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "lobue")
	then.AssertThat(s.T(), err, is.Nil())
	loBueIdPattern := regexp.MustCompile(`<span class="lobue-id">G[A-Z\d]{9}</span><span class="checksum" [^>]+>\d</span>`)
	router := main.NewRouter()
	response := performGetRequest(router, "/")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	responseBody := response.Body.String()
	then.AssertThat(s.T(), loBueIdPattern.MatchString(responseBody), is.True())
}

func (s *Suite) Test_LoBue_Json_Endpoint() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "lobue")
	then.AssertThat(s.T(), err, is.Nil())
	router := main.NewRouter()
	response := performGetRequest(router, "/json")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	var jsonResponse JsonResponse
	err = json.NewDecoder(response.Body).Decode(&jsonResponse)
	then.AssertThat(s.T(), err, is.Nil())
	then.AssertThat(s.T(), len(jsonResponse.Id), is.EqualTo(11))
	then.AssertThat(s.T(), jsonResponse.Id[0:1], is.EqualTo("G"))
}

func (s *Suite) Test_MCP_Info_Page_Is_Returned() {
	// other tests in this suite set ID_TYPE_TO_GENERATE and don't clean it up (test order dependent),
	// so restore the "unset" state that this fallback assertion relies on
	previousValue, hadPreviousValue := os.LookupEnv("ID_TYPE_TO_GENERATE")
	err := os.Unsetenv("ID_TYPE_TO_GENERATE")
	then.AssertThat(s.T(), err, is.Nil())
	defer func() {
		if hadPreviousValue {
			err := os.Setenv("ID_TYPE_TO_GENERATE", previousValue)
			then.AssertThat(s.T(), err, is.Nil())
		}
	}()
	router := main.NewRouter()
	response := performGetRequest(router, "/mcp-info")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	// the page must render the full MCP server URL that users can copy-paste into their KI tool;
	// the test environment has no ID_TYPE_TO_GENERATE deployment mapping, so it falls back to the request host
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "http://example.com/mcp"), is.True())
}

func (s *Suite) Test_MCP_Info_Page_Shows_Public_Origin_In_Production_Configuration() {
	err := os.Setenv("ID_TYPE_TO_GENERATE", "MALO")
	then.AssertThat(s.T(), err, is.Nil())
	defer func() {
		err := os.Unsetenv("ID_TYPE_TO_GENERATE")
		then.AssertThat(s.T(), err, is.Nil())
	}()
	router := main.NewRouter()
	response := performGetRequest(router, "/mcp-info")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	// in production the request never carries the public domain (the Azure Functions host forwards
	// it internally), so the page must show the mapped public origin, not the internal host
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "https://markt.lokations.id/mcp"), is.True())
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "http://example.com/mcp"), is.False())
	// the Cursor snippet needs nothing but the URL, because the server is anonymous
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "~/.cursor/mcp.json"), is.True())
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "\"mcpServers\": {\n    \"id-generator\": {\n      \"url\": \"https://markt.lokations.id/mcp\"\n    }"), is.True())
	// likewise for Gemini CLI: only "httpUrl", no oauth block and no login text
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "~/.gemini/settings.json"), is.True())
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "\"mcpServers\": {\n    \"id-generator\": {\n      \"httpUrl\": \"https://markt.lokations.id/mcp\"\n    }"), is.True())
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "/mcp auth"), is.False())
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "oauth"), is.False())
	then.AssertThat(s.T(), strings.Contains(response.Body.String(), "https://geminicli.com/docs/tools/mcp-server/"), is.True())
}

func (s *Suite) Test_Stylesheet_Is_Returned() {
	router := main.NewRouter()
	response := performGetRequest(router, "/style")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
}

// Test_Stylesheet_Keeps_Pages_Inside_Phone_Width pins the rules that keep the 33 character
// MeLo-ID and the code blocks of /mcp-info inside a phone screen. They are needed on every width,
// hence they must not move into a media query.
func (s *Suite) Test_Stylesheet_Keeps_Pages_Inside_Phone_Width() {
	router := main.NewRouter()
	response := performGetRequest(router, "/style")
	outsideMediaQueries, _, _ := strings.Cut(response.Body.String(), "@media")
	for _, rule := range []string{
		`(?m)^#content\s*\{\s*min-width:\s*0;\s*\}`,
		`(?m)^#content-and-navbar\s*\{\s*min-width:\s*min\(20\.25rem,\s*calc\(100%\s*\+\s*4rem\)\);\s*\}`,
		`(?m)^#content h1\s*\{\s*overflow-wrap:\s*anywhere;\s*\}`,
		`(?m)^\.mcp-info p code\s*\{\s*overflow-wrap:\s*anywhere;\s*\}`,
	} {
		then.AssertThat(s.T(), regexp.MustCompile(rule).MatchString(outsideMediaQueries), is.True())
	}
}

// splitAtMediaBlock returns the content of the first `@media <query>` block and the stylesheet
// without that block. The block ends at the first closing brace at the start of a line.
func splitAtMediaBlock(css, query string) (inside, rest string) {
	block := regexp.MustCompile(`(?ms)^@media ` + regexp.QuoteMeta(query) + `\s*\{(.*?)^\}`).FindStringSubmatchIndex(css)
	if block == nil {
		return "", css
	}
	return css[block[2]:block[3]], css[:block[0]] + css[block[1]:]
}

// Test_Stylesheet_Keeps_Footer_Usable_On_Phones pins that on phones and small tablets the footer
// text starts below the logo and the footer links are high enough to tap.
func (s *Suite) Test_Stylesheet_Keeps_Footer_Usable_On_Phones() {
	router := main.NewRouter()
	response := performGetRequest(router, "/style")
	narrow, rest := splitAtMediaBlock(response.Body.String(), "(max-width: 959px)")
	for _, rule := range []string{
		`(?m)^\s*footer\s*\{\s*background-position:\s*center 0\.75rem;\s*padding-top:\s*3\.5rem;\s*\}`,
		`(?m)^\s*#footer-content a\s*\{\s*display:\s*inline-block;\s*padding:\s*0\.7rem 0\.4rem;\s*\}`,
	} {
		then.AssertThat(s.T(), regexp.MustCompile(rule).MatchString(narrow), is.True())
		then.AssertThat(s.T(), regexp.MustCompile(rule).MatchString(rest), is.False())
	}
}

// Test_Stylesheet_Keeps_Pills_And_Copy_Button_Tappable_On_Phones pins the paddings which make the
// site pills, the sister-app pills and the copy button of /mcp-info at least 40px high on phones.
func (s *Suite) Test_Stylesheet_Keeps_Pills_And_Copy_Button_Tappable_On_Phones() {
	router := main.NewRouter()
	response := performGetRequest(router, "/style")
	phoneWidth, rest := splitAtMediaBlock(response.Body.String(), "(max-width: 600px)")
	for _, rule := range []string{
		`(?m)^\s*#others a\s*\{\s*padding:\s*0\.7rem 0\.9rem;\s*\}`,
		`(?m)^\s*#solutions a\s*\{\s*padding:\s*0\.7rem 1rem;\s*\}`,
		`(?m)^\s*\.mcp-url-box button\s*\{\s*padding:\s*0\.8rem 0\.9rem;\s*\}`,
	} {
		then.AssertThat(s.T(), regexp.MustCompile(rule).MatchString(phoneWidth), is.True())
		then.AssertThat(s.T(), regexp.MustCompile(rule).MatchString(rest), is.False())
	}
}

func (s *Suite) Test_HfStylesheet_Is_Returned() {
	router := main.NewRouter()
	response := performGetRequest(router, "/hfstyle")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
}
func (s *Suite) Test_Logo_Is_Returned() {
	router := main.NewRouter()
	response := performGetRequest(router, "/logo")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
}
func (s *Suite) Test_Symbol_Is_Returned() {
	router := main.NewRouter()
	response := performGetRequest(router, "/symbol")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
}
func (s *Suite) Test_Favicon_Is_Returned() {
	router := main.NewRouter()
	response := performGetRequest(router, "/favicon")
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
}

// the three Roboto font endpoints are the only static asset endpoints without a test;
// they are asserted a little more strictly than the older tests above: the embedded
// font has to actually arrive at the client, not just a 200 with an empty body
func (s *Suite) Test_Roboto_Regular_Is_Returned() {
	s.assertFontIsReturned("/roboto-regular")
}
func (s *Suite) Test_Roboto_Medium_Is_Returned() {
	s.assertFontIsReturned("/roboto-medium")
}
func (s *Suite) Test_Roboto_Bold_Is_Returned() {
	s.assertFontIsReturned("/roboto-bold")
}

func (s *Suite) assertFontIsReturned(path string) {
	router := main.NewRouter()
	response := performGetRequest(router, path)
	then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
	then.AssertThat(s.T(), response.Header().Get("Content-Type"), is.EqualTo("font/ttf"))
	then.AssertThat(s.T(), len(response.Body.Bytes()) > 0, is.True())
}

func (s *Suite) Test_All_Id_Pages_Link_To_Mako_Prozesse() {
	previousValue, hadPreviousValue := os.LookupEnv("ID_TYPE_TO_GENERATE")
	defer func() {
		if hadPreviousValue {
			_ = os.Setenv("ID_TYPE_TO_GENERATE", previousValue)
		} else {
			_ = os.Unsetenv("ID_TYPE_TO_GENERATE")
		}
	}()
	titles := map[string]string{
		"MALO":  "<title>MarktlokationsId-Generator",
		"NELO":  "<title>NetzlokationsId-Generator",
		"MELO":  "<title>MesslokationsId-Generator",
		"TRID":  "<title>Technische Ressource Id-Generator",
		"SRID":  "<title>Steuerbare Ressource Id-Generator",
		"LOBUE": "<title>Lokationsbündel-Id-Generator",
	}
	for idType, title := range titles {
		err := os.Setenv("ID_TYPE_TO_GENERATE", idType)
		then.AssertThat(s.T(), err, is.Nil())
		response := performGetRequest(main.NewRouter(), "/")
		then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
		then.AssertThat(s.T(), strings.Contains(response.Body.String(), title), is.True())
		then.AssertThat(s.T(), strings.Contains(response.Body.String(),
			`<a class="mako" href="https://mako-prozesse.hochfrequenz.app">MaKo-Prozesse</a>`), is.True())
	}
}

// Test_Footer_Links_Order pins the uniform footer order of the Hochfrequenz apps:
// app-specific links first, then the common ones, with "Impressum" as the last link.
func (s *Suite) Test_Footer_Links_Order() {
	previousValue, hadPreviousValue := os.LookupEnv("ID_TYPE_TO_GENERATE")
	defer func() {
		if hadPreviousValue {
			_ = os.Setenv("ID_TYPE_TO_GENERATE", previousValue)
		} else {
			_ = os.Unsetenv("ID_TYPE_TO_GENERATE")
		}
	}()
	// every anchor from its opening tag to the closing tag, across any inner markup
	linkPattern := regexp.MustCompile(`(?s)<a\b[^>]*>(.*?)</a>`)
	tagPattern := regexp.MustCompile(`<[^>]*>`)
	whitespacePattern := regexp.MustCompile(`\s+`)
	anchorOpeningPattern := regexp.MustCompile(`<a[\s>]`)
	expectedOrder := []string{"Hochfrequenz", "JSON", "MCP", "GitHub", "Datenschutz", "Impressum"}
	testCases := []struct {
		idType string
		path   string
	}{
		{"malo", "/"},
		{"melo", "/"},
		{"nelo", "/"},
		{"srid", "/"},
		{"trid", "/"},
		{"lobue", "/"},
		{"malo", "/mcp-info"},
	}
	for _, testCase := range testCases {
		s.Run(testCase.idType+testCase.path, func() {
			err := os.Setenv("ID_TYPE_TO_GENERATE", testCase.idType)
			then.AssertThat(s.T(), err, is.Nil())
			response := performGetRequest(main.NewRouter(), testCase.path)
			then.AssertThat(s.T(), response.Code, is.EqualTo(http.StatusOK))
			responseBody := response.Body.String()
			footerStart := strings.Index(responseBody, "<footer>")
			footerEnd := strings.Index(responseBody, "</footer>")
			then.AssertThat(s.T(), footerStart >= 0 && footerEnd > footerStart, is.True())
			if footerStart < 0 || footerEnd <= footerStart {
				return
			}
			footer := responseBody[footerStart:footerEnd]
			var linkTexts []string
			for _, match := range linkPattern.FindAllStringSubmatch(footer, -1) {
				text := tagPattern.ReplaceAllString(match[1], "")
				linkTexts = append(linkTexts, strings.TrimSpace(whitespacePattern.ReplaceAllString(text, " ")))
			}
			then.AssertThat(s.T(), linkTexts, is.EqualTo(expectedOrder))
			// independent cross-check: no anchor in the footer escapes the text comparison
			then.AssertThat(s.T(), len(anchorOpeningPattern.FindAllString(footer, -1)), is.EqualTo(len(expectedOrder)))
		})
	}
}
