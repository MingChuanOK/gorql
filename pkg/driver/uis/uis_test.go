package uis

import (
	"strings"
	"testing"

	"github.com/douglaslim/gorql"
)

type Test struct {
	Name                string // Name of the test
	RQL                 string // Input RQL query
	ExpectedWhere       string // Expected Where clause output
	ExpectedLimit       string // Expected Limit output (only checked when non-empty)
	ExpectedOffset      string // Expected Offset output (only checked when non-empty)
	WantParseError      bool   // Test should raise an error when parsing the RQL query
	WantTranslatorError bool   // Test should raise an error when translating
}

func (test *Test) Run(t *testing.T) {
	p, err := gorql.NewParser(nil)
	if err != nil {
		t.Fatalf("(%s) New parser error :%v\n", test.Name, err)
	}

	rqlNode, err := p.Parse(strings.NewReader(test.RQL))
	if test.WantParseError != (err != nil) {
		t.Fatalf("(%s) Expecting parse error :%v\nGot error : %v", test.Name, test.WantParseError, err)
	}
	if test.WantParseError {
		return
	}

	uisTranslator := NewUISTranslator(rqlNode)
	where, err := uisTranslator.Where()
	if test.WantTranslatorError != (err != nil) {
		t.Fatalf("(%s) Expecting translator error :%v\nGot error : %v\n\tWhere = %s", test.Name, test.WantTranslatorError, err, where)
	}
	if test.WantTranslatorError {
		return
	}

	if where != test.ExpectedWhere {
		t.Fatalf("(%s) Translated Where clause doesn't match expected: '%s' vs '%s'", test.Name, where, test.ExpectedWhere)
	}

	if test.ExpectedLimit != "" {
		l := uisTranslator.Limit()
		if l != test.ExpectedLimit {
			t.Fatalf("(%s) Limit doesn't match expected: '%s' vs '%s'", test.Name, l, test.ExpectedLimit)
		}
	}

	if test.ExpectedOffset != "" {
		o := uisTranslator.Offset()
		if o != test.ExpectedOffset {
			t.Fatalf("(%s) Offset doesn't match expected: '%s' vs '%s'", test.Name, o, test.ExpectedOffset)
		}
	}
}

var tests = []Test{
	{
		Name:                `Empty RQL`,
		RQL:                 ``,
		ExpectedWhere:       `()`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `Basic EQ operator`,
		RQL:                 `eq(foo,42)`,
		ExpectedWhere:       `(foo=42)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `Simple equal style`,
		RQL:                 `foo=42`,
		ExpectedWhere:       `(foo=42)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `AND operator`,
		RQL:                 `and(eq(foo,42),eq(price,10))`,
		ExpectedWhere:       `(foo=42,price=10)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `AND operator with simple equal style`,
		RQL:                 `foo=42&price=10`,
		ExpectedWhere:       `(foo=42,price=10)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `OR operator`,
		RQL:                 `or(eq(foo,42),eq(price,10))`,
		ExpectedWhere:       `(foo=42|price=10)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `LIKE operator`,
		RQL:                 `like(foo,weird)`,
		ExpectedWhere:       `(foo=weird)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `MATCH operator`,
		RQL:                 `match(foo,weird)`,
		ExpectedWhere:       `(foo=weird)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `IN operator`,
		RQL:                 `in(foo,[hello,world])`,
		ExpectedWhere:       `(foo=hello,foo=world)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `Nested AND and OR operators`,
		RQL:                 `or(and(eq(foo,42),eq(price,10)),eq(bar,hello))`,
		ExpectedWhere:       `(foo=42,price=10|bar=hello)`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `Limit and Offset`,
		RQL:                 `eq(foo,42)&limit(10,20)`,
		ExpectedWhere:       `(foo=42)`,
		ExpectedLimit:       `10`,
		ExpectedOffset:      `20`,
		WantParseError:      false,
		WantTranslatorError: false,
	},
	{
		Name:                `Unmanaged RQL operator`,
		RQL:                 `missing_operator(foo,42)`,
		ExpectedWhere:       ``,
		WantParseError:      false,
		WantTranslatorError: true,
	},
	{
		Name:                `Invalid RQL query (Unescaped character)`,
		RQL:                 `like(foo,hello world)`,
		ExpectedWhere:       ``,
		WantParseError:      true,
		WantTranslatorError: false,
	},
	{
		Name:                `Invalid RQL query (Missing comma)`,
		RQL:                 `and(eq(foo,42)eq(price,10))`,
		ExpectedWhere:       ``,
		WantParseError:      true,
		WantTranslatorError: false,
	},
	{
		Name:                `Invalid field name`,
		RQL:                 `eq(foo%20tot,42)`,
		ExpectedWhere:       ``,
		WantParseError:      false,
		WantTranslatorError: true,
	},
	{
		Name:                `Invalid field name 2`,
		RQL:                 `eq(foo*,toto)`,
		ExpectedWhere:       ``,
		WantParseError:      false,
		WantTranslatorError: true,
	},
}

func TestUISTranslator(t *testing.T) {
	for _, test := range tests {
		test.Run(t)
	}
}

func TestSetAndDeleteOpFunc(t *testing.T) {
	p, err := gorql.NewParser(nil)
	if err != nil {
		t.Fatalf("New parser error :%v\n", err)
	}
	rqlNode, err := p.Parse(strings.NewReader(`eq(foo,42)`))
	if err != nil {
		t.Fatalf("Parse error :%v\n", err)
	}
	uisTranslator := NewUISTranslator(rqlNode)

	uisTranslator.DeleteOpFunc("eq")
	_, err = uisTranslator.Where()
	if err == nil {
		t.Fatalf("Expected translator error after deleting EQ op, got nil")
	}

	uisTranslator.SetOpFunc("eq", func(n *gorql.RqlNode) (string, error) {
		return "custom=result", nil
	})
	where, err := uisTranslator.Where()
	if err != nil {
		t.Fatalf("Unexpected translator error after setting custom op func: %v", err)
	}
	if where != "(custom=result)" {
		t.Fatalf("Unexpected Where result after custom op func: '%s'", where)
	}
}
