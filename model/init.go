package model

import (
	"github.com/go-pg/pg/v10"
)

var pgDB *pg.DB

func init() {
	// opt, err := pg.ParseURL(config.DBConnectionURL)
	// if err != nil {
	// 	panic(err)
	// }

	// pgDB = pg.Connect(opt)

	// if err := pgDB.Ping(context.Background()); err != nil {
	// 	panic(err)
	// }

}
