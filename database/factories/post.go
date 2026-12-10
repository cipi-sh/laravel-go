package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{
		Title:       fake.Sentence(),
		Slug:        fake.Unique().Slug(),
		Excerpt:     new(fake.Sentence()),
		Body:        fake.Paragraph(),
		PublishedAt: new(fake.Now()),
	}
}).For("user", User)

func Draft(_ *factory.Faker, post *models.Post) {
	post.PublishedAt = nil
}
