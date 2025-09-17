/*
 *@author  chengkenli
 *@project srAnr
 *@package util
 *@file    auth
 *@date    2025/6/11 23:08
 */

package util

import "os"

func init() {
	go func() {
		for {
			select {
			case <-Instglobal.vaild:
				// 校验配置文件中的元数据配置信息
				if Read.Udf.Localpath.Main == "" || Read.Udf.Port == 0 {
					Loggrs.Error("configuration error")
					os.Exit(-1)
				}
			}
		}
	}()
}
