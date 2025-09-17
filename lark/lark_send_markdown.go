/*
 *@author  chengkenli
 *@project StarRocksDict
 *@package lark
 *@file    lark_test
 *@date    2025/4/10 15:39
 */

package lark

import (
	"fmt"
	"github.com/go-resty/resty/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"udf-fsnotify/util"
)

func Send2Markdown(title, message, uri string, roboots []string) {
	body := strings.NewReplacer("\n", "<br>").Replace(message)
	msg := fmt.Sprintf(`
{
  "msg_type": "interactive",
  "card": {
    "schema": "2.0",
    "config": {
      "update_multi": true,
      "style": {
        "text_size": {
          "normal_v2": {
            "default": "normal",
            "pc": "normal",
            "mobile": "heading"
          }
        }
      }
    },
    "body": {
      "direction": "vertical",
      "padding": "12px 12px 12px 12px",
      "elements": [
        {
          "tag": "markdown",
          "content": "%s",
          "text_align": "left",
          "text_size": "normal_v2",
          "margin": "0px 0px 0px 0px"
        },
        {
          "tag": "button",
          "text": {
            "tag": "plain_text",
            "content": "其他"
          },
          "type": "default",
          "width": "default",
          "size": "medium",
          "behaviors": [
            {
              "type": "open_url",
              "default_url": "%s",
              "pc_url": "",
              "ios_url": "",
              "android_url": ""
            }
          ],
          "margin": "0px 0px 0px 0px"
        }
      ]
    },
    "header": {
      "title": {
        "tag": "plain_text",
        "content": "%s"
      },
      "subtitle": {
        "tag": "plain_text",
        "content": "%s"
      },
      "template": "blue",
      "padding": "12px 12px 12px 12px"
    }
  }
}`, body, uri, filepath.Base(os.Args[0]), title)

	var wg sync.WaitGroup
	for _, roboot := range roboots {
		wg.Add(1)
		go func(roboot string) {
			defer wg.Done()
			r := restys(fmt.Sprintf("https://open.feishu.cn/open-apis/bot/v2/hook/%s", roboot), msg)
			util.Loggrs.Info(string(r))
		}(roboot)
	}
	wg.Wait()
}

func restys(uri, body string) []byte {
	var respones *resty.Response
	if util.Read.Schema.Larkproxy != "" {
		//发送POST请求并处理响应
		var err error
		respones, err = resty.New().SetProxy(util.Read.Schema.Larkproxy).R().
			SetHeader("Content-Type", "application/json;charset=utf-8").
			SetBody(body).
			Post(uri)
		if err != nil {
			util.Loggrs.Error(err.Error())
			util.Loggrs.Error(string(respones.Body()))
		}
	} else {
		var err error
		respones, err = resty.New().R().
			SetHeader("Content-Type", "application/json;charset=utf-8").
			SetBody(body).
			Post(uri)
		if err != nil {
			util.Loggrs.Error(err.Error())
			util.Loggrs.Error(string(respones.Body()))
		}
	}
	return respones.Body()
}
