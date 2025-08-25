package repository

import (
	"context"
	"golang-database/entity"
)

type CommentRepository interface {
	Insert(context context.Context, comment entity.Comment) (entity.Comment, error)
	FindById(context context.Context, commentId int32) (entity.Comment, error)
	FindAll(context context.Context) ([]entity.Comment, error)
}