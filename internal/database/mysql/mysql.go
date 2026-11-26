package mysql

import (
	"errors"
	"fmt"
	"net"

	"github.com/ShivpujanKr-NITJsr/internal/config"
	"github.com/ShivpujanKr-NITJsr/internal/database"
	"github.com/ShivpujanKr-NITJsr/internal/model"
	"github.com/ShivpujanKr-NITJsr/internal/repository"
	mysqlDriver "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func init() {
	database.Register("mysql", connect)
}

type connection struct {
	db    *gorm.DB
	close func() error
}

func connect(cfg config.DatabaseConfig) (database.Connection, error) {
	dsn := cfg.DSN
	if dsn == "" {
		mysqlCfg := cfg.MySQL
		if mysqlCfg.Host == "" || mysqlCfg.Port == "" || mysqlCfg.User == "" || mysqlCfg.Database == "" {
			return nil, fmt.Errorf("mysql host, port, user, and database must be configured")
		}
		dsn = (&mysqlDriver.Config{
			User:      mysqlCfg.User,
			Passwd:    mysqlCfg.Password,
			Net:       "tcp",
			Addr:      net.JoinHostPort(mysqlCfg.Host, mysqlCfg.Port),
			DBName:    mysqlCfg.Database,
			ParseTime: true,
			Params: map[string]string{
				"charset": "utf8mb4",
			},
		}).FormatDSN()
	}

	db, err := gorm.Open(gormmysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect to mysql: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get mysql connection pool: %w", err)
	}
	if err := db.AutoMigrate(&model.Cat{}); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("migrate cat table: %w", err)
	}

	return &connection{db: db, close: sqlDB.Close}, nil
}

func (c *connection) Close() error {
	return c.close()
}

func (c *connection) GetCats() ([]model.Cat, error) {
	cats := make([]model.Cat, 0)
	if err := c.db.Order("id ASC").Find(&cats).Error; err != nil {
		return nil, err
	}
	return cats, nil
}

func (c *connection) GetCat(id int) (*model.Cat, error) {
	var cat model.Cat
	if err := c.db.First(&cat, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrCatNotFound
		}
		return nil, err
	}
	return &cat, nil
}

func (c *connection) CreateCat(cat *model.Cat) error {
	if cat == nil {
		return errors.New("cat cannot be nil")
	}
	return c.db.Create(cat).Error
}

func (c *connection) UpdateCat(id int, cat *model.Cat) error {
	if cat == nil {
		return errors.New("cat cannot be nil")
	}

	result := c.db.Model(&model.Cat{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":  cat.Name,
		"color": cat.Color,
		"breed": cat.Breed,
		"price": cat.Price,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		_, err := c.GetCat(id)
		return err
	}
	cat.Id = id
	return nil
}

func (c *connection) DeleteCat(id int) error {
	result := c.db.Delete(&model.Cat{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return repository.ErrCatNotFound
	}
	return nil
}
