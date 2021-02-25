package schema

import (
	"context"
	"errors"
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

func (_ *QueryResolver) AdminDashboard(ctx context.Context, args adminDashboardArgs) (adminDashboardResponse, error) {

	if !isAdmin(ctx) {
		return adminDashboardResponse{}, errors.New("not admin")
	}

	return adminDashboardResponse{
		pagination: args.Pagination,
	}, nil
}

func (a adminDashboardResponse) UncheckedBooks() ([]uncheckedBook, error) {
	result := make([]uncheckedBook, 0)
	books, err := clippingService.HomelessBooks(50, int(a.pagination.Offset))

	if err != nil {
		return result, err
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

type exportDataArgs struct {
	Destination string
	Args        string
}

func (QueryResolver) ExportData(ctx context.Context, args exportDataArgs) (bool, error) {
	// TODO: set to
	return false, nil
}
