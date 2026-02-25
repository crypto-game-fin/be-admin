package repositories

import (
	"errors"
	"sync"

	"gorm.io/gorm"
)

type RepositoriesInstance struct {
	CryptoPocket CryptoPocketRepository
	Payment      PaymentRepository
	Gather       GatherRepository
}

var (
	Repositories *RepositoriesInstance
	once         sync.Once
)

func Init(db *gorm.DB) error {
	if db == nil {
		return errors.New("db connection cannot be nil")
	}
	if Repositories != nil {
		return nil
	}

	once.Do(func() {
		Repositories = &RepositoriesInstance{
			CryptoPocket: NewCryptoPocketRepository(db),
			Payment:      NewPaymentRepository(db),
			Gather:       NewGatherRepository(db),
		}
	})

	return nil
}
