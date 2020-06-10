//go:generate go-bindata -ignore=\.go -pkg=schema -o=bindata.go ./...
package schema

import (
	"bytes"
	"context"
)

type QueryResolver struct{}

type queryResolverPayload struct {
	Offset *int32
}

func (_ *QueryResolver) Book(ctx context.Context, args queryResolverPayload) *book {
	offset := 0

	if args.Offset != nil {
		offset = int(*args.Offset)
	}
	return &book{
		offset: offset,
	}
}

func String() string {
	buf := bytes.Buffer{}
	for _, name := range AssetNames() {
		b := MustAsset(name)
		buf.Write(b)

		// Add a newline if the file does not end in a newline.
		if len(b) > 0 && b[len(b)-1] != '\n' {
			buf.WriteByte('\n')
		}
	}

	return buf.String()
}
