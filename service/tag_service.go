package service

import (
	"context"
	"notus/repo"
)

type TagService interface {
	ListTags(ctx context.Context, limit, offest int) ([]repo.Tag, error)
	CreateTag(ctx context.Context, tag repo.Tag) error
	DeleteTag(ctx context.Context, id string) error
	GetTag(ctx context.Context, id string) (repo.Tag, error)
}


type tagService struct {
	tagRepo repo.TagRepo
}

func (t tagService) ListTags(ctx context.Context, limit, offest int) ([]repo.Tag, error) {
	//TODO implement me
	panic("implement me")
}

func (t tagService) CreateTag(ctx context.Context, tag repo.Tag) error {
	//TODO implement me
	panic("implement me")
}

func (t tagService) DeleteTag(ctx context.Context, id string) error {
	//TODO implement me
	panic("implement me")
}

func (t tagService) GetTag(ctx context.Context, id string) (repo.Tag, error) {
	//TODO implement me
	panic("implement me")
}

