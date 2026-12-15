// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package exkube

import (
	"os"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type ClientConfig struct {
	QPS        float32
	Burst      int
	Kubeconfig string
}

// New returns a kubernetes client.
// It tries first with in-cluster config, if it fails it will try with out-of-cluster config.
func New(cc *ClientConfig) (kubernetes.Interface, error) {
	client, err := NewInCluster(cc)
	if err == nil {
		return client, nil
	}
	return newClientset(cc.fallbackConfig())
}

// NewFromConfig returns a new out-of-cluster kubernetes client.
func NewFromConfig(cc *ClientConfig) (kubernetes.Interface, error) {
	return newClientset(newRestConfigFromConfig(cc))
}

// NewInCluster returns a new in-cluster kubernetes client.
func NewInCluster(cc *ClientConfig) (kubernetes.Interface, error) {
	return newClientset(newRestConfigInCluster(cc))
}

func newClientset(config *rest.Config, err error) (kubernetes.Interface, error) {
	if err != nil {
		return nil, err
	}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	return clientset, nil
}

// newRestConfigInCluster returns a new in-cluster kubernetes rest client.
func newRestConfigInCluster(cc *ClientConfig) (config *rest.Config, err error) {
	// creates the in-cluster config
	config, err = rest.InClusterConfig()
	if err != nil {
		return
	}
	cc.apply(config)
	return
}

// newRestConfigFromConfig returns a new out-of-cluster kubernetes client.
func newRestConfigFromConfig(cc *ClientConfig) (config *rest.Config, err error) {
	// use the current context in kubeconfig
	config, err = clientcmd.BuildConfigFromFlags("", cc.Kubeconfig)
	if err != nil {
		return
	}
	cc.apply(config)
	return
}

func NewRestConfig(cc *ClientConfig) (*rest.Config, error) {
	config, err := newRestConfigInCluster(cc)
	if err == nil {
		return config, nil
	}
	return cc.fallbackConfig()
}

func (cc ClientConfig) fallbackConfig() (*rest.Config, error) {
	if cc.Kubeconfig == "" {
		dir, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		cc.Kubeconfig = filepath.Join(dir, ".kube", "config")
	}
	return newRestConfigFromConfig(&cc)
}

func (cc *ClientConfig) apply(config *rest.Config) {
	if cc.QPS > 0.0 {
		config.QPS = cc.QPS // the default is rest.DefaultQPS which is 5.0
	}

	if cc.Burst > 0 {
		config.Burst = cc.Burst // the default is rest.DefaultBurst which is 10
	}
}
