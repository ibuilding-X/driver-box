package mqtt

import (
	paho "github.com/eclipse/paho.mqtt.golang"
	plugins0 "github.com/ibuilding-x/driver-box/internal/plugins"
	internalmqtt "github.com/ibuilding-x/driver-box/internal/plugins/mqtt"
)

var instance = new(internalmqtt.Plugin)

func RegisterPlugin() {
	plugins0.Manager.Register(internalmqtt.ProtocolName, instance)
}

// GetClient 根据连接 key 获取 MQTT 插件中的 MQTT 客户端。
// connectionKey 对应 config 配置文件中 connections 对象的 key。
// 连接不存在、未启用或初始化失败时返回 error。
// 返回的客户端由 driver-box 统一管理，请勿调用 Disconnect 或影响插件自身的订阅。
//
// 示例：
//
//	client, err := mqtt.GetClient("connection-1")
func GetClient(connectionKey string) (paho.Client, error) {
	return instance.GetClient(connectionKey)
}
