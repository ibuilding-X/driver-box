package mqtt

import (
	"errors"
	"fmt"
	"sync"

	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/ibuilding-x/driver-box/driverbox/config"
	"github.com/ibuilding-x/driver-box/driverbox/helper"
	"github.com/ibuilding-x/driver-box/driverbox/plugin"
	"github.com/ibuilding-x/driver-box/internal/logger"
	lua "github.com/yuin/gopher-lua"
	"go.uber.org/zap"
)

const ProtocolName = "mqtt"

type Plugin struct {
	logger     *zap.Logger           // 日志
	connectors map[string]*connector // mqtt连接池
	connMu     sync.RWMutex          // 连接池读写锁
	ls         *lua.LState           // lua 虚拟机
}

// Initialize 初始化日志、配置、接收回调
func (p *Plugin) Initialize(logger *zap.Logger, c config.Config, ls *lua.LState) {
	p.logger = logger
	p.ls = ls

	// 初始化连接池
	if err := p.initConnPool(c); err != nil {
		logger.Error("init mqtt connector error", zap.Error(err))
	}

}

func (p *Plugin) initConnPool(c config.Config) error {
	connectors := make(map[string]*connector)
	for k, connection := range c.Connections {
		var connectConfig ConnectConfig
		if err := helper.Map2Struct(connection, &connectConfig); err != nil {
			p.logger.Error(fmt.Sprintf("unmarshal mqtt config error: %s", err.Error()))
			continue
		}
		if !connectConfig.Enable {
			logger.Logger.Warn("mqtt connection is disable", zap.String("connectionKey", k))
			continue
		}
		connectConfig.ConnectionKey = k
		conn := &connector{
			plugin: p,
			config: connectConfig,
		}
		err := conn.connect(connectConfig)
		if err != nil {
			p.logger.Error(fmt.Sprintf("mqtt connect error: %s", err.Error()))
			continue
		}
		connectors[k] = conn
	}

	p.connMu.Lock()
	p.connectors = connectors
	p.connMu.Unlock()
	return nil
}

// GetClient 根据连接 key 获取 MQTT 客户端。
// connectionKey 对应 config 配置文件中 connections 对象的 key。
// 返回的客户端由 driver-box 统一管理，请勿调用 Disconnect 或影响插件自身的订阅。
func (p *Plugin) GetClient(connectionKey string) (paho.Client, error) {
	p.connMu.RLock()
	conn, ok := p.connectors[connectionKey]
	p.connMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("mqtt connection key %q not found", connectionKey)
	}
	if conn == nil || conn.client == nil {
		return nil, fmt.Errorf("mqtt client for connection key %q is not initialized", connectionKey)
	}
	return conn.client, nil
}

// Connector 连接器
func (p *Plugin) Connector(deviceId string) (plugin.Connector, error) {
	// 获取连接key
	device, ok := helper.CoreCache.GetDevice(deviceId)
	if !ok {
		return nil, errors.New("not found device connection key")
	}
	p.connMu.RLock()
	connectors := p.connectors
	c, ok := connectors[device.ConnectionKey]
	p.connMu.RUnlock()
	if !ok {
		helper.Logger.Error("not found connection key, key is ", zap.String("key", device.ConnectionKey), zap.Any("connections", connectors))
		return nil, errors.New("not found connection key, key is " + device.ConnectionKey)
	}
	return c, nil
}

// Destroy 销毁驱动
func (p *Plugin) Destroy() error {
	if p.ls != nil {
		helper.Close(p.ls)
	}
	p.connMu.Lock()
	connectors := p.connectors
	p.connectors = nil
	p.connMu.Unlock()
	for _, conn := range connectors {
		if conn == nil || conn.client == nil {
			continue
		}
		conn := conn
		go func() {
			conn.client.Disconnect(0)
		}()
	}
	return nil
}
