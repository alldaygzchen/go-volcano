package repository

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"scm.tutorabc.com/tgo-framework/go-log"
)

// InitCnCallIndexes 建立必要索引
func InitCnCallIndexes(repo *CnCallRepository) {
	ctx := context.Background()

	phoneIndexModel := mongo.IndexModel{
		Key:    bson.D{{"phone", 1}},
		Options: options.Index().SetName("cn_call_phone_idx"),
	}

	if _, err := repo.Collection().Indexes().CreateOne(ctx, phoneIndexModel); err != nil {
		if !isDuplicateIndexError(err) {
			log.Error("Failed to create phone index", "error", err)
		} else {
			log.Info("Phone index already exists")
		}
	} else {
		log.Info("Phone index created successfully")
	}
}

func (r *CnCallRepository) Collection() *mongo.Collection {
	return r.BaseRepository.collection
}

// isDuplicateIndexError 判斷是否為索引已存在錯誤
func isDuplicateIndexError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "already exists") ||
		strings.Contains(msg, "Index with name") ||
		strings.Contains(msg, "An index with the same name already exists")
}
