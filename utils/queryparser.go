package utils

import (
	"encoding/json"
	"log"
	"net/url"
	"strconv"
	"strings"
	"task-management/apperrors"
	builderclause "task-management/builder/clause"
	"task-management/constants"
	"time"

	"gorm.io/gorm/clause"
)

type QueryParams url.Values

type Filter struct {
	FilterParam string
	ModelField  string
}

type Query struct {
	Filters          []Filter
	DateRangeFields  []Filter
	EpochRangeFields []Filter
	SearchFields     []string
	SortFields       map[string]string
}

func (qp QueryParams) MarshalJSON() ([]byte, error) {
	params := map[string]string{}
	for key, value := range qp {
		params[key] = value[0]
	}
	return json.Marshal(params)
}

func (qp QueryParams) Decode(query Query) (conds []clause.Expression, err error) {
	conds = append(conds, qp.parseSearchFields(query.SearchFields)...)
	conds = append(conds, qp.parseFilters(query.Filters)...)
	conds = append(conds, qp.parseEpochRangeFields(query.EpochRangeFields)...)
	conds = append(conds, qp.parseSortFields(query.SortFields)...)
	dateFields, err := qp.parseDateRangeFields(query.DateRangeFields)
	conds = append(conds, dateFields...)
	return
}

func (qp QueryParams) parseFilters(filters []Filter) (conds []clause.Expression) {
	for _, filter := range filters {
		value, ok := qp[filter.FilterParam]
		if !ok {
			continue
		}
		conds = append(conds, clause.Eq{Column: filter.ModelField, Value: value[0]})
	}
	return
}

func (qp QueryParams) parseEpochRangeFields(filters []Filter) (conds []clause.Expression) {
	for _, filter := range filters {
		from, ok := qp[filter.FilterParam+"_from"]
		if !ok {
			continue
		}
		to, ok := qp[filter.FilterParam+"_to"]
		if !ok {
			continue
		}
		gte := clause.Gte{Column: filter.ModelField, Value: from[0]}
		lte := clause.Lte{Column: filter.ModelField, Value: to[0]}
		conds = append(conds, gte, lte)
	}
	return
}

func (qp QueryParams) parseDateRangeFields(filters []Filter) (conds []clause.Expression, err error) {
	for _, filter := range filters {
		from, ok := qp[filter.FilterParam+"_from"]
		if !ok {
			continue
		}
		to, ok := qp[filter.FilterParam+"_to"]
		if !ok {
			continue
		}
		fromTime, err := strconv.ParseInt(from[0], constants.DecimalBase, constants.Int64Bits)
		if err != nil {
			log.Println(err.Error())
			return nil, &apperrors.InvalidRequestDataError
		}
		toTime, err := strconv.ParseInt(to[0], constants.DecimalBase, constants.Int64Bits)
		if err != nil {
			log.Println(err.Error())
			return nil, &apperrors.InvalidRequestDataError
		}
		gte := clause.Gte{Column: filter.ModelField, Value: time.Unix(fromTime, 0)}
		lte := clause.Lte{Column: filter.ModelField, Value: time.Unix(toTime, 0)}
		conds = append(conds, gte, lte)
	}
	return
}

func (qp QueryParams) parseSearchFields(fields []string) (conds []clause.Expression) {
	query, ok := qp["q"]
	if !ok {
		return
	}
	q := "%" + query[0] + "%"
	var likeClause []clause.Expression
	for _, field := range fields {
		likeClause = append(likeClause, builderclause.ILike{Column: field, Value: q})
	}
	log.Println("len of like clause is ", len(likeClause))
	if len(likeClause) == 1 {
		conds = append(conds, clause.And(likeClause...))
	} else {
		conds = append(conds, clause.Or(likeClause...))
	}
	return
}

func (qp QueryParams) parseSortFields(fields map[string]string) (conds []clause.Expression) {
	sortFields, ok := qp["sort"]
	if !ok || len(fields) == 0 {
		modelField := "created_at"
		conds = append(conds, clause.OrderBy{
			Expression: clause.Expr{
				SQL: " ? DESC", Vars: []interface{}{modelField}, WithoutParentheses: true,
			},
		})
		return
	}
	for _, sortField := range sortFields {
		sortOrder := "asc"
		if strings.HasPrefix(sortField, "-") {
			sortOrder = "desc"
			sortField = strings.TrimPrefix(sortField, "-")
		}
		modelField, ok := fields[sortField]
		if !ok {
			continue
		}
		conds = append(conds, clause.OrderBy{
			Expression: clause.Expr{
				SQL: modelField + " " + sortOrder, WithoutParentheses: true,
			},
		})
	}
	return
}
