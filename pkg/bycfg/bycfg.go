package bycfg

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"

	"github.com/BingyanStudio/config-center-next/pkg/rpc"
	"github.com/go-playground/errors/v5"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
	"google.golang.org/grpc"
)

func getConfig[T any](appName string, configName string) (T, error) {
	var res T

	resp, err := rpc.ConfigCenter.GetConfig(context.Background(), &rpc.GetConfigRequest{
		ApplicationName: appName,
		ConfigName:      configName,
	})
	if err != nil {
		return res, errors.Wrap(err, "failed to get config")
	}

	switch any(res).(type) {
	case string:
		return any(resp.Value).(T), nil
	default:
		switch resp.Type {
		case "json":
			err := json.Unmarshal([]byte(resp.Value), &res)
			if err != nil {
				return res, errors.Wrap(err, "failed to unmarshall json config")
			}
			return res, nil
		case "yaml":
			err := yaml.Unmarshal([]byte(resp.Value), &res)
			if err != nil {
				return res, errors.Wrap(err, "failed to unmarshall yaml config")
			}
			return res, nil
		case "toml":
			err := toml.Unmarshal([]byte(resp.Value), &res)
			if err != nil {
				return res, errors.Wrap(err, "failed to unmarshall toml config")
			}
			return res, nil
		default:
			return res, fmt.Errorf("unexpected kv config type %s", resp.Type)
		}
	}
}

type BycfgLogger interface {
	Info(msg string, keyvals ...any)
	Error(msg string, keyvals ...any)
}

type BycfgParams[T any] struct {
	NeedRestart    func(oldValue, newValue T) bool
	ReloadCallback func(newValue T) error
	Logger         BycfgLogger
}

type dummyLogger struct{}

func (dummyLogger) Info(string, ...any)  {}
func (dummyLogger) Error(string, ...any) {}

var defaultLogger BycfgLogger = dummyLogger{}

func (p *BycfgParams[T]) setDefault() {
	if p.NeedRestart == nil {
		p.NeedRestart = func(oldValue, newValue T) bool {
			return !reflect.DeepEqual(oldValue, newValue)
		}
	}
	if p.ReloadCallback == nil {
		p.ReloadCallback = func(newValue T) error {
			return nil
		}
	}
	if p.Logger == nil {
		p.Logger = defaultLogger
	}
}

type Bycfg[T any] struct {
	applicationName string
	configName      string
	needRestart     func(oldValue, newValue T) bool
	reloadCallback  func(newValue T) error
	logger          BycfgLogger

	muConfig sync.RWMutex
	config   T

	muReload sync.Mutex
}

func (c *Bycfg[T]) getConfig() (T, error) {
	return getConfig[T](c.applicationName, c.configName)
}

func (c *Bycfg[T]) restart() error {
	_, err := rpc.ConfigCenter.RestartApplication(context.Background(), &rpc.RestartApplicationRequest{
		ApplicationName: c.applicationName,
	})
	if err != nil {
		return errors.Wrap(err, "failed to restart pod")
	}
	return nil
}

func Init(target string) (*grpc.ClientConn, error) {
	return rpc.InitClient(target)
}

func New[T any](applicationName string, configName string, p *BycfgParams[T]) (*Bycfg[T], error) {
	if rpc.ConfigCenter == nil {
		return nil, fmt.Errorf("bycfg not initialized: call bycfg.Init(target) first")
	}

	params := BycfgParams[T]{}
	if p != nil {
		params = *p
	}
	params.setDefault()

	res := Bycfg[T]{
		applicationName: applicationName,
		configName:      configName,
		needRestart:     params.NeedRestart,
		reloadCallback:  params.ReloadCallback,
		logger:          params.Logger,
	}

	value, err := res.getConfig()
	if err != nil {
		return nil, errors.Wrap(err, "failed to get config")
	}

	res.config = value
	return &res, nil
}

func (c *Bycfg[T]) Get() T {
	c.muConfig.RLock()
	defer c.muConfig.RUnlock()
	return c.config
}

func (c *Bycfg[T]) Reload() (err error) {
	c.muReload.Lock()
	defer c.muReload.Unlock()

	newValue, err := c.getConfig()
	if err != nil {
		return errors.Wrap(err, "failed to get config")
	}

	c.muConfig.RLock()
	oldValue := c.config
	c.muConfig.RUnlock()

	if c.needRestart(oldValue, newValue) {
		err := c.restart()
		if err != nil {
			return errors.Wrap(err, "failed to restart")
		}
		return nil
	}

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("failed to call reload callback: %v", r)
		}
	}()
	err = c.reloadCallback(newValue)
	if err != nil {
		return errors.Wrap(err, "failed to call reload callback")
	}

	c.muConfig.Lock()
	c.config = newValue
	c.muConfig.Unlock()

	return nil
}
