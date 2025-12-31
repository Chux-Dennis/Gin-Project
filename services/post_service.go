package services

import (
	"errors"
	"time"
	"github.com/google/uuid"
	"gin/models"
)

var posts = map[string]models.Post{
	"1": {
		ID:      "1",
		Title:   "First Post",
		Content: "Welcome to my blog",
		Author:  "Admin",
		
	},
	"2": {
		ID:      "2",
		Title:   "Studying Go Concurrency",
		Content: "Why Go is simple and powerful",
		Author:  "Chux",
	},
}


func CreatePost(title, content, author string) models.Post {
	post := models.Post{
		ID:        uuid.NewString(),
		Title:     title,
		Content:   content,
		Author:    author,
		CreatedAt: time.Now(),
	}

	posts[post.ID] = post
	return post
}

func GetAllPosts() []models.Post {
	result := make([]models.Post, 0, len(posts))
	for _, post := range posts {
		result = append(result, post)
	}
	return result
}

func GetPostByID(id string) (models.Post, error) {
	post, ok := posts[id]
	if !ok {
		return models.Post{}, errors.New("post not found")
	}
	return post, nil
}

func UpdatePost(id, title, content string) (models.Post, error) {
	post, ok := posts[id]
	if !ok {
		return models.Post{}, errors.New("post not found")
	}

	post.Title = title
	post.Content = content
	posts[id] = post

	return post, nil
}

func DeletePost(id string) error {
	if _, ok := posts[id]; !ok {
		return errors.New("post not found")
	}
	delete(posts, id)
	return nil
}
