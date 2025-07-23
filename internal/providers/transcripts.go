package providers

import (
	"fmt"
	"github.com/webitel/wlog"
	"time"
)

type Transcript struct {
	Val  string
	Name string
	Time time.Time
	Log  *wlog.Logger
}

func NewTranscript(name string, log *wlog.Logger) Transcript {
	return Transcript{
		Val:  "",
		Name: name,
		Log:  log.With(wlog.String("role", name)),
	}
}

func (t *Transcript) Reset() map[string]any {
	log := map[string]any{
		"time": t.Time,
		"text": t.Val,
		"name": t.Name,
	}
	t.Log.Debug(fmt.Sprintf("%s say: %s", t.Name, t.Val))
	t.Val = ""
	t.Time = time.Now()
	return log
}

func (t *Transcript) Live(v string) {
	t.Val += v
	t.Time = time.Now()
}
