package sdb

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	qp "github.com/daostas/query_parser"
)

// Having принимает условие объектом в формате фильтров (безопасно для данных от клиента):
//
//	"having": {"count(*)[>]": 1, "sum(total)[<-]": 100}
//
// Ключ — агрегат (count/sum/avg/min/max) от колонки или count(*), либо колонка группировки,
// и необязательный знак в квадратных скобках (как в фильтрах query-строки).
// Выражение собирается из белого списка, значение экранирует query_parser —
// произвольный SQL передать нельзя. Условия объединяются через AND.

var havingKeyRegexp = regexp.MustCompile(`^\s*(?:(?i:(count|sum|avg|min|max))\(\s*(\*|\w+)\s*\)|(\w+))\s*(\[[^\]]*\])?\s*$`)

// ParseHaving преобразует объект условий HAVING в SQL. Можно вызвать заранее,
// чтобы проверить условие от клиента и вернуть 400 до выполнения запроса.
func ParseHaving(value any) (string, error) {
	var conditions map[string]any
	switch t := value.(type) {
	case map[string]any:
		conditions = t
	case Map:
		conditions = t
	default:
		return "", errors.New(`having must be an object, e.g. {"count(*)[>]": 1}`)
	}

	// Порядок ключей фиксируем, чтобы один и тот же фильтр давал одинаковый SQL
	keys := make([]string, 0, len(conditions))
	for key := range conditions {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		part, err := parseHavingCondition(key, conditions[key])
		if err != nil {
			return "", err
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, " and "), nil
}

func parseHavingCondition(key string, value any) (string, error) {
	match := havingKeyRegexp.FindStringSubmatch(key)
	if match == nil {
		return "", fmt.Errorf("invalid having key %q", key)
	}

	var expr string
	switch fn, arg, column := strings.ToUpper(match[1]), match[2], match[3]; {
	case column != "":
		expr = quoteFieldIdentifier(column)
	case arg == "*":
		if fn != "COUNT" {
			return "", fmt.Errorf("invalid having key %q: only count(*) is allowed", key)
		}
		expr = "COUNT(*)"
	default:
		expr = fmt.Sprintf("%s(%s)", fn, quoteFieldIdentifier(arg))
	}

	var str string
	switch v := value.(type) {
	case string:
		str = v
	case float64, bool:
		str = fmt.Sprint(v)
	case nil:
		str = "null"
	default:
		return "", fmt.Errorf("invalid having value for %q", key)
	}
	if str == "" {
		return "", fmt.Errorf("empty having value for %q", key)
	}
	// OR-синтаксис фильтров (a||b=c) в having не поддерживается
	if strings.Contains(str, "||") {
		return "", fmt.Errorf("invalid having value for %q", key)
	}

	// Знак и значение разбирает query_parser — так же, как фильтры из query-строки.
	// Колонку подставляем заглушкой: выражение уже собрано выше.
	param, err := qp.QueryFormat("x"+match[4], str)
	if err != nil {
		return "", fmt.Errorf("invalid having condition %q: %w", key, err)
	}
	if len(param.KeyArray) != 1 || param.KeyArray[0] != "x" || param.Value == "" {
		return "", fmt.Errorf("invalid having condition %q", key)
	}

	return fmt.Sprintf("%s%s %s %s", expr, param.Type, param.Sign, param.Value), nil
}
