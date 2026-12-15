package store

import (
	"net/http"
	"strconv"
)

type PaginnationStruct struct {
	Limit  int    `json:"limit" validate:"gte=5, lte=20"`
	Offset int    `json:"offset" validate:"gte=0"`
	Sort   string `json:"sort" validate:"oneof=asc desc"`
}

func (p PaginnationStruct) CheckQuery(r *http.Request) (*PaginnationStruct, error) {
	var pagination PaginnationStruct
	vals := r.URL.Query()
	var limit int
	var offset int
	sort := vals.Get("sort")
	strLimit := vals.Get("limit")
	if strLimit != "" {
		var err error
		limit, err = strconv.Atoi(strLimit)
		if err != nil {
			return nil, err
		}
	}
	offsetStr := vals.Get("offset")
	if offsetStr != "" {
		var err error
		offset, err = strconv.Atoi(offsetStr)
		if err != nil {
			return nil, err
		}
	}
	pagination = PaginnationStruct{
		Limit:  limit,
		Offset: offset,
		Sort:   sort,
	}
	return &pagination, nil
}
