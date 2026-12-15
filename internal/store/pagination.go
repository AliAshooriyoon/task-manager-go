package store

import (
	"net/http"
	"strconv"
)

type PaginnationStruct struct {
	Limit  int    `json:"limit" validate:"gte=5,lte=20"`
	Offset int    `json:"offset" validate:"gte=0"`
	Sort   string `json:"sort" validate:"oneof=asc desc"`
}

func (p PaginnationStruct) CheckQuery(r *http.Request) (*PaginnationStruct, error) {
	pagination := p

	vals := r.URL.Query()

	if strLimit := vals.Get("limit"); strLimit != "" {
		limit, err := strconv.Atoi(strLimit)
		if err != nil {
			return nil, err
		}
		pagination.Limit = limit
	}

	if offsetStr := vals.Get("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil {
			return nil, err
		}
		pagination.Offset = offset
	}

	if sort := vals.Get("sort"); sort != "" {
		pagination.Sort = sort
	}

	return &pagination, nil
}
