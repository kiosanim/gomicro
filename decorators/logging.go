package decorators

import (
	"context"
	"fmt"
	"github.com/kiosanim/gomicro/services"
	"github.com/kiosanim/gomicro/types"
	"time"
)

type LoggingService struct {
	next services.Service
}

func NewLoggingService(next services.Service) services.Service {
	return &LoggingService{
		next: next,
	}
}
func (s *LoggingService) GetPerson(ctx context.Context) (person *types.Person, err error) {
	defer func(start time.Time) {
		//In a real world application, send the messages to a centralized log solution
		fmt.Printf("person_name:%s | err:%v | took:%v\n", person.Name, err, time.Since(start))
	}(time.Now())
	return s.next.GetPerson(ctx)
}
