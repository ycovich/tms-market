package repository

import (
	"context"

	"market/services/products/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoReviews struct {
	collection *mongo.Collection
}

func NewMongoReviews(database *mongo.Database) MongoReviews {
	return MongoReviews{collection: database.Collection("reviews")}
}

func (r MongoReviews) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "productid", Value: 1},
			{Key: "createdat", Value: -1},
			{Key: "id", Value: -1},
		},
		Options: options.Index().SetName("reviews_product_created"),
	})
	return err
}

func (r MongoReviews) Create(ctx context.Context, review model.Review) error {
	_, err := r.collection.InsertOne(ctx, review)
	return err
}

func (r MongoReviews) ByProduct(
	ctx context.Context,
	productID int64,
	limit int,
	offset int64,
) ([]model.Review, int64, error) {
	filter := bson.M{"productid": productID}
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	cursor, err := r.collection.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "createdat", Value: -1}, {Key: "id", Value: -1}}).
		SetLimit(int64(limit)).
		SetSkip(offset))
	if err != nil {
		return nil, 0, err
	}

	var reviews []model.Review
	if err = cursor.All(ctx, &reviews); err != nil {
		return nil, 0, err
	}
	return reviews, total, nil
}
