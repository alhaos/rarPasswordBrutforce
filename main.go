package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mholt/archives"
)

func main() {

	t := time.Now()

	data, err := os.ReadFile(`C:\repo\rarPasswordBrutforce\data\Ц22.rar`)
	if err != nil {
		panic(err)
	}

	handler := func(_ context.Context, _ archives.FileInfo) error {
		return nil
	}

	format := archives.Rar{}
	reader := bytes.NewReader(data)

	for n := range 9999 {
		pass := fmt.Sprintf("%d", n)
		format.Password = pass

		reader.Reset(data)

		err = format.Extract(context.Background(), reader, handler)
		if err == nil {
			fmt.Printf("Пароль найден: %s\n", pass)
			fmt.Printf("time: %+v", time.Since(t))
			break
		}
	}
}
