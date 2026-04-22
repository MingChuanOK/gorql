package uis

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/douglaslim/gorql"
	"github.com/douglaslim/gorql/pkg/driver"
)

type Translator struct {
	rootNode *gorql.RqlRootNode
	OpsDic   map[string]driver.TranslatorOpFunc
}

type AlterValueFunc func(interface{}) (interface{}, error)

var keepValueFunc = AlterValueFunc(func(value interface{}) (interface{}, error) {
	v, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("unable to convert %v to string", value)
	}
	return fmt.Sprintf(`%v`, v), nil
})

var convert = AlterValueFunc(func(value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case time.Time:
		return newDateTimeFromTime(v), nil
	}
	return value, nil
})

func (mt *Translator) SetOpFunc(op string, f driver.TranslatorOpFunc) {
	mt.OpsDic[strings.ToUpper(op)] = f
}

func (mt *Translator) DeleteOpFunc(op string) {
	delete(mt.OpsDic, strings.ToUpper(op))
}

func (mt *Translator) Where() (string, error) {
	if mt.rootNode == nil {
		return "", nil
	}
	where, err := mt.where(mt.rootNode.Node)
	return fmt.Sprintf("(%s)", where), err
}

func (mt *Translator) Limit() (limit string) {
	if mt.rootNode == nil {
		return
	}
	l := mt.rootNode.Limit()
	if l != "" && strings.ToUpper(l) != "INFINITY" {
		v, _ := strconv.Atoi(l)
		limit = fmt.Sprintf(`%d`, v)
	}
	return
}

func (mt *Translator) Offset() (offset string) {
	if mt.rootNode != nil && mt.rootNode.Offset() != "" {
		v, _ := strconv.Atoi(mt.rootNode.Offset())
		offset = fmt.Sprintf(`%d`, v)
	}
	return
}

func (mt *Translator) where(n *gorql.RqlNode) (string, error) {
	if n == nil {
		return ``, nil
	}
	f := mt.OpsDic[strings.ToUpper(n.Op)]
	if f == nil {
		return "", fmt.Errorf("no TranslatorOpFunc for op : '%s'", n.Op)
	}
	return f(n)
}

func NewUISTranslator(r *gorql.RqlRootNode) (mt *Translator) {
	mt = &Translator{r, map[string]driver.TranslatorOpFunc{}}

	mt.SetOpFunc(driver.AndOp, mt.GetJoinTranslatorOpFunc(strings.ToLower(driver.AndOp)))
	mt.SetOpFunc(driver.OrOp, mt.GetJoinTranslatorOpFunc(strings.ToLower(driver.OrOp)))
	mt.SetOpFunc(driver.EqOp, mt.GetFieldValueTranslatorFunc(strings.ToLower(driver.EqOp), convert))
	mt.SetOpFunc(driver.LikeOp, mt.GetFieldValueTranslatorFunc("regex", keepValueFunc))
	mt.SetOpFunc(driver.MatchOp, mt.GetFieldValueTranslatorFunc("regex", keepValueFunc))
	mt.SetOpFunc(driver.InOp, mt.GetSliceTranslatorFunc(strings.ToLower(driver.InOp), convert))
	return
}

func (mt *Translator) GetJoinTranslatorOpFunc(op string) driver.TranslatorOpFunc {
	return func(n *gorql.RqlNode) (s string, err error) {
		var ops []string
		for _, a := range n.Args {
			switch v := a.(type) {
			case *gorql.RqlNode:
				var tempS string
				tempS, err = mt.where(v)
				if err != nil {
					return "", err
				}
				ops = append(ops, tempS)
			default:
				return "", fmt.Errorf("%s operation need query as arguments", op)
			}
		}
		if op == strings.ToLower(driver.AndOp) {
			return fmt.Sprintf(`%s`, strings.Join(ops, ",")), nil
		} else if op == strings.ToLower(driver.OrOp) {
			return fmt.Sprintf(`%s`, strings.Join(ops, "|")), nil
		} else {
			return "", fmt.Errorf("unsupported operator %s for join translator", op)
		}
	}
}

func (mt *Translator) GetFieldValueTranslatorFunc(op string, alterValueFunc AlterValueFunc) driver.TranslatorOpFunc {
	return func(n *gorql.RqlNode) (s string, err error) {
		sep := ""
		for i, a := range n.Args {
			s += sep
			var tempS string
			if i == 0 {
				if gorql.IsValidField(a.(string)) {
					tempS = a.(string)
				} else {
					return "", fmt.Errorf("first argument must be a valid field name (arg: %v)", a)
				}
			} else {
				convertedValue, err := alterValueFunc(a)
				if err != nil {
					return "", err
				}
				s += fmt.Sprintf(`%v`, convertedValue)
			}
			s += tempS
			sep = fmt.Sprintf(`=`)
		}
		return fmt.Sprintf(`%s`, s), nil
	}
}

func (mt *Translator) GetSliceTranslatorFunc(op string, alterValueFunc AlterValueFunc) driver.TranslatorOpFunc {
	return func(n *gorql.RqlNode) (s string, err error) {
		var values []string
		var field string
		if len(n.Args) > 0 {
			a := n.Args[0]
			if gorql.IsValidField(a.(string)) {
				field = a.(string)
			} else {
				return "", fmt.Errorf("first argument must be a valid field name (arg: %s)", a)
			}
		}
		subArgs := n.Args[1:]
		if len(subArgs) > 1 {
			return "", fmt.Errorf("expect enclosed arrays with square brackets argument")
		}
		groupNode, ok := subArgs[0].(*gorql.RqlNode)
		if !ok {
			return "", fmt.Errorf("expected group node but got %v", subArgs[0])
		}
		if len(groupNode.Args) < 2 {
			return "", fmt.Errorf("array of values not found")
		}
		for _, a := range groupNode.Args[1:] {
			convertedValue, err := alterValueFunc(a)
			if err != nil {
				return "", err
			}
			values = append(values, fmt.Sprintf("%s=%v", field, convertedValue))
		}
		s += fmt.Sprintf(`%s`, strings.Join(values, ","))
		return fmt.Sprintf(`%s`, s), nil
	}
}

func newDateTimeFromTime(t time.Time) int64 {
	return t.Unix()*1e3 + int64(t.Nanosecond())/1e6
}
