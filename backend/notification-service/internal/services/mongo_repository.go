package services

import (
	"context"
	"time"

	"notification-service/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoRepository struct {
	preferences *mongo.Collection
	records     *mongo.Collection
	inApp       *mongo.Collection
	adminUsers  *mongo.Collection
}

func NewMongoRepository(db *mongo.Database) (*MongoRepository, error) {
	repo := &MongoRepository{
		preferences: db.Collection("notification_preferences"),
		records:     db.Collection("notification_records"),
		inApp:       db.Collection("in_app_notifications"),
		adminUsers:  db.Client().Database("auth_db").Collection("auth_users"),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := repo.records.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "eventId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "createdAt", Value: -1}}},
		{Keys: bson.D{{Key: "expireAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	if err != nil {
		return nil, err
	}
	_, err = repo.inApp.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "eventId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "createdAt", Value: -1}}},
		{Keys: bson.D{{Key: "audienceRole", Value: 1}, {Key: "createdAt", Value: -1}}},
		{Keys: bson.D{{Key: "createdAt", Value: 1}}},
	})
	if err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *MongoRepository) HasActiveAdmins(ctx context.Context) (bool, error) {
	count, err := r.adminUsers.CountDocuments(ctx, bson.M{
		"role":   "admin",
		"status": bson.M{"$ne": "suspended"},
	})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *MongoRepository) GetUserRole(ctx context.Context, userID string) (string, error) {
	var user struct {
		Role   string `bson:"role"`
		Status string `bson:"status"`
	}
	if err := r.adminUsers.FindOne(ctx, bson.M{"_id": userID}).Decode(&user); err != nil {
		return "", err
	}
	if user.Status == "suspended" {
		return "", nil
	}
	return user.Role, nil
}

func (r *MongoRepository) GetPreference(ctx context.Context, userID string) (*models.Preference, error) {
	var preference models.Preference
	err := r.preferences.FindOne(ctx, bson.M{"_id": userID}).Decode(&preference)
	if err == mongo.ErrNoDocuments {
		return &models.Preference{UserID: userID, EmailEnabled: true}, nil
	}
	return &preference, err
}

func (r *MongoRepository) SavePreference(ctx context.Context, preference models.Preference) error {
	_, err := r.preferences.UpdateOne(ctx, bson.M{"_id": preference.UserID}, bson.M{"$set": bson.M{
		"emailEnabled": preference.EmailEnabled,
		"updatedAt":    preference.UpdatedAt,
	}}, options.Update().SetUpsert(true))
	return err
}

func (r *MongoRepository) CreateRecord(ctx context.Context, record models.Record) (bool, error) {
	_, err := r.records.InsertOne(ctx, record)
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	return err == nil, err
}

func (r *MongoRepository) UpdateRecord(ctx context.Context, eventID, status, summary string) error {
	_, err := r.records.UpdateOne(ctx, bson.M{"eventId": eventID}, bson.M{"$set": bson.M{
		"status": status, "errorSummary": summary, "updatedAt": time.Now().UTC(),
	}})
	return err
}

func (r *MongoRepository) GetRecord(ctx context.Context, eventID string) (*models.Record, error) {
	var record models.Record
	err := r.records.FindOne(ctx, bson.M{"eventId": eventID}).Decode(&record)
	return &record, err
}

func (r *MongoRepository) ListRecords(ctx context.Context, userID string, page, size int) ([]models.Record, int64, error) {
	filter := bson.M{"userId": userID}
	total, err := r.records.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	cursor, err := r.records.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetSkip(int64((page-1)*size)).SetLimit(int64(size)))
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	items := make([]models.Record, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *MongoRepository) CreateInAppNotification(ctx context.Context, notification models.InAppNotification) (bool, error) {
	_, err := r.inApp.InsertOne(ctx, notification)
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	return err == nil, err
}

func (r *MongoRepository) ListInAppNotifications(ctx context.Context, userID, role string, size int) ([]models.InAppNotification, error) {
	filter := inAppAudienceFilter(userID, role)
	cursor, err := r.inApp.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetLimit(int64(size)))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]models.InAppNotification, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *MongoRepository) ListInAppNotificationHistory(ctx context.Context, userID, role string, page, size int) ([]models.InAppNotification, int64, error) {
	filter := inAppAudienceFilter(userID, role)
	total, err := r.inApp.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 || int64(page-1) > (total-1)/int64(size) {
		return []models.InAppNotification{}, total, nil
	}
	cursor, err := r.inApp.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetSkip(int64((page-1)*size)).
		SetLimit(int64(size)))
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	items := make([]models.InAppNotification, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *MongoRepository) CountUnreadInAppNotifications(ctx context.Context, userID, role string) (int64, error) {
	filter := inAppAudienceFilter(userID, role)
	filter["isRead"] = false
	return r.inApp.CountDocuments(ctx, filter)
}

func (r *MongoRepository) MarkInAppNotificationRead(ctx context.Context, userID, role, id string, readAt time.Time) (bool, error) {
	filter := inAppAudienceFilter(userID, role)
	filter["_id"] = id
	result, err := r.inApp.UpdateOne(ctx, filter, bson.M{"$set": bson.M{
		"isRead": true, "readAt": readAt,
	}})
	if err != nil {
		return false, err
	}
	return result.MatchedCount > 0, nil
}

func (r *MongoRepository) MarkAllInAppNotificationsRead(ctx context.Context, userID, role string, readAt time.Time) (int64, error) {
	filter := inAppAudienceFilter(userID, role)
	filter["isRead"] = false
	result, err := r.inApp.UpdateMany(ctx, filter, bson.M{"$set": bson.M{
		"isRead": true, "readAt": readAt,
	}})
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

func (r *MongoRepository) DeleteExpiredInAppNotifications(ctx context.Context, cutoff time.Time) (int64, error) {
	result, err := r.inApp.DeleteMany(ctx, bson.M{"createdAt": bson.M{"$lt": cutoff}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func inAppAudienceFilter(userID, role string) bson.M {
	if role == "admin" {
		return bson.M{"$or": []bson.M{
			{"userId": userID},
			{"audienceRole": "admin"},
		}}
	}
	return bson.M{"userId": userID}
}
