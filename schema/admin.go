package schema

import (
	"context"
	"errors"
	"net/http"
)

type adminDashboardArgs struct {
	Pagination paginationLegacy
}

type adminDashboardResponse struct {
	pagination paginationLegacy
}

type uncheckedBook struct {
	title string
}

func (QueryResolver) AdminDashboard(ctx context.Context, args adminDashboardArgs) (result adminDashboardResponse, err error) {

	if !isAdmin(ctx) {
		err = NewGraphQLHttpError(http.StatusForbidden, errors.New("not admin"))
		return
	}

	result.pagination = args.Pagination
	return
}

func (a adminDashboardResponse) UncheckedBooks(ctx context.Context) ([]uncheckedBook, error) {
	result := make([]uncheckedBook, 0)
	books, err := clippingService.HomelessBooks(ctx, 50, int(a.pagination.Offset))

	if err != nil {
		return result, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	for _, b := range books {
		result = append(result, uncheckedBook{
			title: b,
		})
	}

	return result, nil
}

func (u uncheckedBook) Title() string {
	return u.title
}
