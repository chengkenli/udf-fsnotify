package util

import (
	"github.com/sirupsen/logrus"
)

const KeyRequestId = "requestId"

var (
	Loggrs *logrus.Logger
	Read   ReadInConf
	H        Hosts
)

type Hosts struct {
	Ip string
}

type ReadInConf struct {
	Udf struct {
		Port int `json:"port"`
		Localpath struct {
			Main string `json:"main"`
			Subf string `json:"subf"`
		} `json:"localpath"`
		Prod struct {
			Username string `json:"username"`
			Privatekey string `json:"privatekey"`
			Vip string `json:"vip"`
			Host []string `json:"host"`
			Remotepath string `json:"remotepath"`
		} `json:"prod"`
	} `json:"udf"`
	Schema struct {
		Larkproxy string `json:"larkproxy"`
		Larkrobot string `json:"larkrobot"`
	} `json:"schema"`
	Log struct {
		Line bool `json:"line"`
		Level int `json:"level"`
		Path string `json:"path"`
		Console bool `json:"console"`
	} `json:"log"`
}
