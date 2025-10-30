package services

import (
	"context"
	"encoding/json"
	"github.com/kiosanim/gomicro/types"
	"math/rand"
	"net/http"
	"strconv"
)

type SwaService struct {
	uri string
}

func NewSwaService(uri string) Service {
	return &SwaService{
		uri: uri,
	}
}

func (s *SwaService) GetPerson(ctx context.Context) (*types.Person, error) {
	personId := strconv.Itoa(rand.Intn(60) + 1)
	resp, err := http.Get(s.uri + "/api/people/" + personId)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	person := &types.Person{}
	err = json.NewDecoder(resp.Body).Decode(person)
	if err != nil {
		return nil, err
	}
	return person, nil
}
