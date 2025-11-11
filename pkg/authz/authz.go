package authz

import (
	"car-pooling-go/pkg/logger"
	"errors"

	"sync"

	"github.com/casbin/casbin/v2"
	fileadapter "github.com/casbin/casbin/v2/persist/file-adapter"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

type Authz struct {
	enforcer    *casbin.Enforcer
	config      AuthzConfig
	logger      logger.Logger
	db          *gorm.DB
	controllers []AuthResolver
	mu          sync.Mutex
}

func NewAuthz(cfg AuthzConfig, db *gorm.DB, logger logger.Logger) *Authz {
	return &Authz{
		config: cfg,
		db:     db,
		logger: logger,
	}
}

func (a *Authz) RegisterController(controllers ...AuthResolver) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, controller := range controllers {
		a.controllers = append(a.controllers, controller)
	}

}

func (a *Authz) InitCasbin() error {
	var e *casbin.Enforcer
	var err error

	if a.config.InitRulePath != "" {
		adapter := fileadapter.NewAdapter(a.config.InitRulePath)
		e, err = casbin.NewEnforcer(a.config.ModelPath, adapter)
		if err != nil {
			return err
		}

		e.AddFunction("contains", Contains)
		e.AddFunction("eq", Eq)

		err = e.LoadPolicy()
		if err != nil {
			return err
		}

		dbAdapter, err := gormadapter.NewAdapterByDB(a.db)
		if err != nil {
			return err
		}
		e.SetAdapter(dbAdapter)
		e.SavePolicy()
	} else {
		dbAdapter, err := gormadapter.NewAdapterByDB(a.db)
		if err != nil {
			return err
		}
		e, err = casbin.NewEnforcer(a.config.ModelPath, dbAdapter)
		if err != nil {
			return err
		}
		err = e.LoadPolicy()
		if err != nil {
			return err
		}
	}

	a.enforcer = e
	//a.seedAdmin()
	return nil
}

func (a *Authz) GetEnforcer() *casbin.Enforcer {
	return a.enforcer
}

// func (a *Authz) seedAdmin() {
// 	for _, ctrl := range a.controllers {
// 		for _, action := range ctrl.GetPermission() {
// 			_, _ = a.enforcer.AddPolicy("admin", ctrl.GetServiceName(), action)
// 		}
// 	}
// }

// func (a *Authz) GetAllPermissions() []Permission {
// 	var perms []Permission
// 	for _, ctrl := range a.controllers {
// 		for _, action := range ctrl.GetPermission() {
// 			perms = append(perms, action)
// 		}
// 	}
// 	return perms
// }

func Contains(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, errors.New("KeyMatchFunc expects exactly two arguments")
	}

	slice, ok1 := args[0].([]string)
	value, ok2 := args[1].(string)
	if !ok1 || !ok2 {
		return nil, errors.New("arguments must be ([]string, string)")
	}

	for _, s := range slice {
		if s == value {
			return true, nil
		}
	}
	return false, nil
}

func Eq(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, errors.New("KeyMatchFunc expects exactly two arguments")
	}

	value1, ok1 := args[0].(string)
	value2, ok2 := args[1].(string)
	if !ok1 || !ok2 {
		return nil, errors.New("arguments must be ([]string, string)")
	}

	return value1 == value2, nil

}

//write function to log

// func isAllowed(ctx context.Context, enforcer *casbin.Enforcer, user User, object, action string) (bool, []string, error) {

// 	return enforcer.EnforceEx(user, object, action)
// }
