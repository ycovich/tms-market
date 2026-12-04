package repository

import (
	"context"
	"time"

	"market/services/products/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type reviewDocument struct {
	ID        string    `bson:"_id"`
	ProductID int64     `bson:"product_id"`
	Author    string    `bson:"author"`
	Rating    int       `bson:"rating"`
	Comment   string    `bson:"comment"`
	CreatedAt time.Time `bson:"created_at"`
}

type MongoReviews struct {
	collection *mongo.Collection
}

func NewMongoReviews(database *mongo.Database) MongoReviews {
	return MongoReviews{collection: database.Collection("reviews")}
}

func (r MongoReviews) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "product_id", Value: 1},
			{Key: "created_at", Value: -1},
			{Key: "_id", Value: -1},
		},
		Options: options.Index().SetName("reviews_product_created"),
	})
	return err
}

func (r MongoReviews) Create(ctx context.Context, review model.Review) error {
	_, err := r.collection.InsertOne(ctx, reviewDocument{
		ID:        review.ID,
		ProductID: review.ProductID,
		Author:    review.Author,
		Rating:    review.Rating,
		Comment:   review.Comment,
		CreatedAt: review.CreatedAt,
	})
	return err
}

func (r MongoReviews) ByProduct(
	ctx context.Context,
	productID int64,
	limit int,
	offset int64,
) ([]model.Review, int64, error) {
	filter := bson.M{"product_id": productID}
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	cursor, err := r.collection.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetLimit(int64(limit)).
		SetSkip(offset))
	if err != nil {
		return nil, 0, err
	}

	var documents []reviewDocument
	if err = cursor.All(ctx, &documents); err != nil {
		return nil, 0, err
	}
	reviews := make([]model.Review, 0, len(documents))
	for _, document := range documents {
		reviews = append(reviews, model.Review{
			ID:        document.ID,
			ProductID: document.ProductID,
			Author:    document.Author,
			Rating:    document.Rating,
			Comment:   document.Comment,
			CreatedAt: document.CreatedAt,
		})
	}
	return reviews, total, nil
}

func (r MongoReviews) StreamByProduct(
	ctx context.Context,
	productID int64,
	yield func(model.Review) error,
) error {
	cursor, err := r.collection.Find(ctx, bson.M{"product_id": productID}, options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}))
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var document reviewDocument
		if err = cursor.Decode(&document); err != nil {
			return err
		}
		review := model.Review{
			ID:        document.ID,
			ProductID: document.ProductID,
			Author:    document.Author,
			Rating:    document.Rating,
			Comment:   document.Comment,
			CreatedAt: document.CreatedAt,
		}
		if err = yield(review); err != nil {
			return err
		}
	}

	return cursor.Err()
}
