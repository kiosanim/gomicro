package api

import (
	"context"
	"github.com/kiosanim/gomicro/internal/pb"
	"github.com/kiosanim/gomicro/services"
)

type SwaGrpcAPI struct {
	pb.UnimplementedSwaGrpcServer
	service services.Service
}

func NewSwaGrpcAPI(service services.Service) *SwaGrpcAPI {
	return &SwaGrpcAPI{
		service: service,
	}
}

func (c *SwaGrpcAPI) GetPerson(ctx context.Context, request *pb.EmptyRequest) (*pb.GetPersonResponse, error) {
	person, err := c.service.GetPerson(context.Background())
	if err != nil {
		return nil, err
	}
	personResponse := &pb.GetPersonResponse{
		Name:      person.Name,
		BirthYear: person.BirthYear,
		EyeColor:  person.EyeColor,
		Gender:    person.Gender,
		HairColor: person.HairColor,
		Height:    person.Height,
		Mass:      person.Mass,
		SkinColor: person.SkinColor,
		HomeWorld: person.HomeWorld,
		Films:     person.Films,
		Species:   person.Species,
		StarShips: person.StarShips,
		Vehicles:  person.Vehicles,
		Url:       person.URL,
		Created:   person.Created,
		Edited:    person.Edited,
	}
	return personResponse, nil
}
