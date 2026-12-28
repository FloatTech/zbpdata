//go:build ignore
// +build ignore

package main

import (
	"crypto/md5"
	"encoding/hex"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"unicode"

	"github.com/fumiama/go-registry"
	"github.com/wdvxdr1123/ZeroBot/utils/helper"
)

const (
	storfilepath = "./Control/stor.spb"
)

func main() {
	c := flag.Bool("c", false, "check repo only")
	flag.Parse()

	es, err := fs.ReadDir(os.DirFS("./"), ".")
	if err != nil {
		panic(err)
	}
	for _, es := range es {
		if es.IsDir() && es.Name()[0] != '.' {
			if !unicode.IsUpper([]rune(es.Name())[0]) {
				panic("failed: 文件夹 " + es.Name() + " 首字母必须为大写")
			}
		}
	}

	data, err := os.ReadFile(storfilepath)
	if err != nil {
		panic(err)
	}
	stor, err := registry.NewStorage(data)
	if err != nil {
		panic(err)
	}
	fmt.Println("已加载现有md5数据")

	if *c {
		return
	}

	var files []string
	fs.WalkDir(os.DirFS("./"), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.Contains(path, "/") && unicode.IsUpper([]rune(path)[0]) {
			files = append(files, path)
		}
		return nil
	})
	fmt.Println(files)

	for _, fn := range files {
		data, err := os.ReadFile(fn)
		if err != nil {
			panic(err)
		}
		buf := md5.Sum(data)
		v := string(buf[:])
		err = stor.Set("data/"+fn, v)
		fmt.Println("set", "data/"+fn, "=", hex.EncodeToString(helper.StringToBytes(v)))
		if err == nil {
			continue
		}
		panic(err)
	}

	data, err = stor.Cat()
	err = os.WriteFile(storfilepath, data, 0644)
	if err != nil {
		panic(err)
	}
	fmt.Println("已刷新md5数据")
}
