package testing

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tpyle/reqx/internal/request"
)

func makeResult(status int, body string, headers map[string][]string, durationMs int64) *request.Result {
	if headers == nil {
		headers = make(map[string][]string)
	}
	return &request.Result{
		StatusCode:  status,
		Body:        []byte(body),
		Headers:     headers,
		DurationMs:  durationMs,
		RequestedAt: time.Now(),
	}
}

func TestRunAssertions_StatusCode(t *testing.T) {
	tests := []struct {
		name     string
		operator string
		value    string
		status   int
		want     bool
	}{
		{"eq pass", "eq", "200", 200, true},
		{"eq fail", "eq", "200", 404, false},
		{"ne pass", "ne", "500", 200, true},
		{"ne fail", "ne", "200", 200, false},
		{"gt pass", "gt", "199", 200, true},
		{"gt fail", "gt", "200", 200, false},
		{"lt pass", "lt", "201", 200, true},
		{"lt fail", "lt", "200", 200, false},
		{"gte pass equal", "gte", "200", 200, true},
		{"gte pass greater", "gte", "199", 200, true},
		{"gte fail", "gte", "201", 200, false},
		{"lte pass equal", "lte", "200", 200, true},
		{"lte fail", "lte", "199", 200, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := request.TestSpec{
				Name:     tt.name,
				Type:     "status_code",
				Operator: tt.operator,
				Value:    tt.value,
			}
			result := makeResult(tt.status, "", nil, 0)
			ar := RunAssertions([]request.TestSpec{spec}, result)
			assert.Equal(t, tt.want, ar[0].Passed, "message: %s", ar[0].Message)
		})
	}
}

func TestRunAssertions_JSONPath(t *testing.T) {
	body := `{"user":{"name":"alice","active":true},"count":5}`

	tests := []struct {
		name       string
		operator   string
		expression string
		value      string
		want       bool
	}{
		{"exists", "exists", "$.user.name", "", true},
		{"not_exists missing", "not_exists", "$.missing", "", true},
		{"not_exists present fails", "not_exists", "$.user.name", "", false},
		{"eq string", "eq", "$.user.name", "alice", true},
		{"eq string fail", "eq", "$.user.name", "bob", false},
		{"eq number", "eq", "$.count", "5", true},
		{"contains", "contains", "$.user.name", "ali", true},
		{"matches regex", "matches", "$.user.name", "^[a-z]+$", true},
		{"matches regex fail", "matches", "$.user.name", "^[0-9]+$", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := request.TestSpec{
				Name:       tt.name,
				Type:       "jsonpath",
				Operator:   tt.operator,
				Expression: tt.expression,
				Value:      tt.value,
			}
			result := makeResult(200, body, nil, 0)
			ar := RunAssertions([]request.TestSpec{spec}, result)
			assert.Equal(t, tt.want, ar[0].Passed, "message: %s", ar[0].Message)
		})
	}
}

func TestRunAssertions_Header(t *testing.T) {
	headers := map[string][]string{
		"Content-Type": {"application/json"},
		"X-Request-Id": {"req-123"},
	}

	tests := []struct {
		name     string
		operator string
		header   string
		value    string
		want     bool
	}{
		{"exists", "exists", "Content-Type", "", true},
		{"not_exists missing", "not_exists", "X-Missing", "", true},
		{"eq", "eq", "X-Request-Id", "req-123", true},
		{"contains", "contains", "Content-Type", "json", true},
		{"case-insensitive header name", "eq", "content-type", "application/json", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := request.TestSpec{
				Name:     tt.name,
				Type:     "header",
				Operator: tt.operator,
				Header:   tt.header,
				Value:    tt.value,
			}
			result := makeResult(200, "", headers, 0)
			ar := RunAssertions([]request.TestSpec{spec}, result)
			assert.Equal(t, tt.want, ar[0].Passed, "message: %s", ar[0].Message)
		})
	}
}

func TestRunAssertions_BodyContains(t *testing.T) {
	spec := request.TestSpec{
		Name:     "body has token",
		Type:     "body_contains",
		Operator: "eq",
		Value:    "access_token",
	}
	result := makeResult(200, `{"access_token":"abc"}`, nil, 0)
	ar := RunAssertions([]request.TestSpec{spec}, result)
	assert.True(t, ar[0].Passed)

	result2 := makeResult(200, `{"error":"denied"}`, nil, 0)
	ar2 := RunAssertions([]request.TestSpec{spec}, result2)
	assert.False(t, ar2[0].Passed)
}

func TestRunAssertions_BodyRegex(t *testing.T) {
	spec := request.TestSpec{
		Name:     "body matches",
		Type:     "body_regex",
		Operator: "matches",
		Value:    `"id":\s*\d+`,
	}
	result := makeResult(200, `{"id": 42}`, nil, 0)
	ar := RunAssertions([]request.TestSpec{spec}, result)
	assert.True(t, ar[0].Passed)

	result2 := makeResult(200, `{"id": "string"}`, nil, 0)
	ar2 := RunAssertions([]request.TestSpec{spec}, result2)
	assert.False(t, ar2[0].Passed)
}

func TestRunAssertions_DurationMs(t *testing.T) {
	spec := request.TestSpec{
		Name:     "fast enough",
		Type:     "duration_ms",
		Operator: "lte",
		Value:    "1000",
	}
	result := makeResult(200, "", nil, 50)
	ar := RunAssertions([]request.TestSpec{spec}, result)
	assert.True(t, ar[0].Passed)

	result2 := makeResult(200, "", nil, 2000)
	ar2 := RunAssertions([]request.TestSpec{spec}, result2)
	assert.False(t, ar2[0].Passed)
}

func TestRunAssertions_UnknownType(t *testing.T) {
	spec := request.TestSpec{
		Name:     "bad type",
		Type:     "unknown_type",
		Operator: "eq",
		Value:    "x",
	}
	result := makeResult(200, "", nil, 0)
	ar := RunAssertions([]request.TestSpec{spec}, result)
	assert.False(t, ar[0].Passed)
	assert.Contains(t, ar[0].Message, "unknown test type")
}

func TestRunAssertions_UnknownOperator(t *testing.T) {
	spec := request.TestSpec{
		Name:     "bad op",
		Type:     "status_code",
		Operator: "nope",
		Value:    "200",
	}
	result := makeResult(200, "", nil, 0)
	ar := RunAssertions([]request.TestSpec{spec}, result)
	assert.False(t, ar[0].Passed)
	assert.Contains(t, ar[0].Message, "unknown operator")
}

func TestRunAssertions_EmptySpecs(t *testing.T) {
	result := makeResult(200, "", nil, 0)
	ar := RunAssertions(nil, result)
	assert.Empty(t, ar)
}
