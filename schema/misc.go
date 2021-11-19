package schema

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
)

type domainAvailableArgs struct {
	Q string
}

var allowedDomainChar = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z"}
var allowedSymbolChar = []string{".", "_", "-"}

func isDomainValid(domain string) error {
	if len(domain) < 3 {
		return errors.New("domain should more than 3 characters")
	}

	if len(domain) > 32 {
		return errors.New("domain should less than 32 characters")
	}
	for _, a := range allowedSymbolChar {
		if strings.HasPrefix(domain, a) {
			return fmt.Errorf("`%s` not allowed at start", a)
		}
		if strings.HasSuffix(domain, a) {
			return fmt.Errorf("`%s` not allowed at end", a)
		}
	}

	notAllowdChars := domain

	for _, a := range allowedDomainChar {
		notAllowdChars = strings.Replace(notAllowdChars, a, "", -1)
	}
	for _, a := range allowedSymbolChar {
		notAllowdChars = strings.Replace(notAllowdChars, a, "", -1)
	}

	if len(notAllowdChars) > 0 {
		return fmt.Errorf("`%s` not allowed", notAllowdChars)
	}

	return nil
}

func (QueryResolver) DomainAvailable(ctx context.Context, args domainAvailableArgs) (bool, error) {
	if err := isDomainValid(args.Q); err != nil {
		return false, err
	}

	exist, err := model.EntClient.User.Query().Where(user.Domain(args.Q)).Exist(ctx)
	if err != nil {
		return false, err
	}

	if exist {
		return false, errors.New("already exists")
	}
	return true, nil

}
