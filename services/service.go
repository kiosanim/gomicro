package services

import (
	"context"
	"github.com/kiosanim/gomicro/types"
)

type Service interface {
	GetPerson(context.Context) (*types.Person, error)
}
