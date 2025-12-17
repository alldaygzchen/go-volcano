package repository

import (
	"Pairotto/Pairotto/dao/mongodb"
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const CnCallAppName = "volcano_call"
const CnCallCollectionName = "cn_data"

type CnCallRepository struct {
	*mongodb.BaseRepository
}

func GenerateCnCallDataKey() string {
	return fmt.Sprintf("%s_%s", CnCallAppName, CnCallCollectionName)

}

func NewCnCallRepository() *CnCallRepository {
	return &CnCallRepository{
		BaseRepository: mongodb.NewBaseRepository(GenerateCnCallDataKey()),
	}
}

// ====== Structs ======
type CnData struct {
	Name     *string    `bson:"name" json:"name"`
	Phone    string    `bson:"phone" json:"phone"`
	Gender   *string    `bson:"gender" json:"gender"`
	Birthday *time.Time `bson:"birthday" json:"birthday"`
	Called   bool      `bson:"called" json:"called"`
}

func (r *CnCallRepository) InsertCnData(ctx context.Context, data CnData) error {
	return r.BaseRepository.Insert(ctx, data)
}

func (r *CnCallRepository) FindByPhone(ctx context.Context, phone string) (*CnData, error) {
	filter := bson.M{"phone": phone}
	var result CnData
	err := r.BaseRepository.FindOne(ctx, filter, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *CnCallRepository) UpdateCalledByPhone(ctx context.Context, phone string, called bool) error {
	filter := bson.M{"phone": phone}
	update := bson.M{"$set": bson.M{"called": called}}
	err := r.BaseRepository.UpdateOne(ctx, filter, update)
	if err != nil {
		// 容忍「找不到文件」的情況（例如打給不在名單的人）
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil // 容忍找不到文件
		}
		return fmt.Errorf("update called status failed for phone %s: %w", phone, err)
	}
	return nil
}

func (r *CnCallRepository) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	filter := bson.M{"phone": phone}
	return r.BaseRepository.Exists(ctx, filter)
}