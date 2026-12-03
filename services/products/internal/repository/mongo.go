package repository

import (
	"context"

	"market/services/products/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoReviews struct{ collection *mongo.Collection }

func NewMongoReviews(database *mongo.Database) MongoReviews {
	return MongoReviews{collection: database.Collection("reviews")}
}
func (r MongoReviews) Create(ctx context.Context, review model.Review) error {
	_, err := r.collection.InsertOne(ctx, review)
	return err
}
func (r MongoReviews) ByProduct(ctx context.Context, productID int64) ([]model.Review, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"productid": productID})
	if err != nil {
		return nil, err
	}
	var reviews []model.Review
	return reviews, cursor.All(ctx, &reviews)
}
