package factories

import (
	"go.laravel.com/factory"

	"github.com/igorkrosh/root-cms/backend/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Email:    fake.Unique().Email(),
		Password: fake.Password(),
		IsActive: true,
	}
})
