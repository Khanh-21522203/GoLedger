package repository

import "github.com/uptrace/bun"

type Store struct {
	db bun.IDB
}
