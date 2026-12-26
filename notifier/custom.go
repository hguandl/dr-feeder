package notifier

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/hguandl/dr-feeder/v2/common"
)

type customNotifier struct {
	APIURL   string `mapstructure:"api_url"`
	TokenEnv string `mapstructure:"token_env"`
}

func (notifier customNotifier) Push(payload common.NotifyPayload) {
	form := url.Values{
		"title":  {payload.Title},
		"body":   {payload.Body},
		"url":    {payload.URL},
		"picurl": {payload.PicURL},
	}
	req, err := http.NewRequest(http.MethodPost, notifier.APIURL, strings.NewReader(form.Encode()))
	if err != nil {
		log.Println(err)
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if notifier.TokenEnv != "" {
		token := os.Getenv(notifier.TokenEnv)
		if token == "" {
			log.Printf("custom notifier: skipping request because %q is unset or empty", notifier.TokenEnv)
			return
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	r, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Println(err)
		return
	}
	defer r.Body.Close()
}
