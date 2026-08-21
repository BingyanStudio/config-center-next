package bycfg

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/BingyanStudio/config-center-next/pkg/rpc"
	"github.com/go-playground/errors/v5"
	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v4"
	"google.golang.org/grpc"
)

func parseValue[T any](configType, value string) (T, error) {
	var res T

	switch any(res).(type) {
	case string:
		return any(value).(T), nil
	default:
		switch configType {
		case "json":
			err := json.Unmarshal([]byte(value), &res)
			if err != nil {
				return res, errors.Wrap(err, "failed to unmarshall json config")
			}
			return res, nil
		case "yaml":
			err := yaml.Unmarshal([]byte(value), &res)
			if err != nil {
				return res, errors.Wrap(err, "failed to unmarshall yaml config")
			}
			return res, nil
		case "toml":
			err := toml.Unmarshal([]byte(value), &res)
			if err != nil {
				return res, errors.Wrap(err, "failed to unmarshall toml config")
			}
			return res, nil
		default:
			return res, fmt.Errorf("unexpected kv config type %s", configType)
		}
	}
}

func getConfig[T any](appName string, configName string) (T, error) {
	resp, err := rpc.ConfigCenter.GetConfig(context.Background(), &rpc.GetConfigRequest{
		ApplicationName: appName,
		ConfigName:      configName,
	})
	if err != nil {
		var res T
		return res, errors.Wrap(err, "failed to get config")
	}
	return parseValue[T](resp.Type, resp.Value)
}

func getConfigLocal[T any](filePath string) (T, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		var res T
		return res, errors.Wrap(err, "failed to read local config file")
	}
	value := string(data)
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".json":
		return parseValue[T]("json", value)
	case ".yaml", ".yml":
		return parseValue[T]("yaml", value)
	case ".toml":
		return parseValue[T]("toml", value)
	default:
		for _, t := range []string{"json", "yaml", "toml"} {
			if v, err := parseValue[T](t, value); err == nil {
				return v, nil
			}
		}
		var res T
		return res, fmt.Errorf("failed to infer config type for %s: unable to parse as json, yaml, or toml", filePath)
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
	localMode       bool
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

func NewLocal[T any](filePath string, p *BycfgParams[T]) (*Bycfg[T], error) {
	params := BycfgParams[T]{}
	if p != nil {
		params = *p
	}
	params.setDefault()

	res := Bycfg[T]{
		localMode:      true,
		needRestart:    params.NeedRestart,
		reloadCallback: params.ReloadCallback,
		logger:         params.Logger,
	}

	value, err := getConfigLocal[T](filePath)
	if err != nil {
		return nil, errors.Wrap(err, "failed to load local config")
	}

	res.config = value
	return &res, nil
}

func NewLocalFromValue[T any](value T, p *BycfgParams[T]) (*Bycfg[T], error) {
	params := BycfgParams[T]{}
	if p != nil {
		params = *p
	}
	params.setDefault()

	res := Bycfg[T]{
		localMode:      true,
		needRestart:    params.NeedRestart,
		reloadCallback: params.ReloadCallback,
		logger:         params.Logger,
	}

	res.config = value
	return &res, nil
}

func (c *Bycfg[T]) Get() T {
	c.muConfig.RLock()
	defer c.muConfig.RUnlock()
	return c.config
}

func (c *Bycfg[T]) apply(newValue T) (err error) {
	c.muReload.Lock()
	defer c.muReload.Unlock()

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

func (c *Bycfg[T]) Reload() (err error) {
	if c.localMode {
		return fmt.Errorf("reload not supported in local mode")
	}
	newValue, err := c.getConfig()
	if err != nil {
		return errors.Wrap(err, "failed to get config")
	}
	return c.apply(newValue)
}

const watchReconnectBackoff = 5 * time.Second

func (c *Bycfg[T]) Watch(ctx context.Context) {
	if c.localMode {
		c.logger.Error("watch not supported in local mode")
		return
	}
	go func() {
		for {
			err := c.watchOnce(ctx)
			if ctx.Err() != nil {
				return
			}
			c.logger.Error("watch stream ended, reconnecting", "config_name", c.configName, "error", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(watchReconnectBackoff):
			}
		}
	}()
}

func (c *Bycfg[T]) watchOnce(ctx context.Context) error {
	stream, err := rpc.ConfigCenter.WatchConfig(ctx, &rpc.WatchConfigRequest{
		ApplicationName: c.applicationName,
		ConfigName:      c.configName,
	})
	if err != nil {
		return err
	}
	for {
		resp, err := stream.Recv()
		if err != nil {
			return err
		}
		if resp.Deleted {
			c.logger.Error("config deleted", "config_name", c.configName)
			continue
		}
		newValue, err := parseValue[T](resp.Type, resp.Value)
		if err != nil {
			c.logger.Error("failed to parse config value", "config_name", c.configName, "error", err)
			continue
		}
		if err := c.apply(newValue); err != nil {
			c.logger.Error("failed to apply config change", "config_name", c.configName, "error", err)
		}
	}
}
