package workers

import (
	"fmt"
	"runtime"
	"time"
)

type MiddlewareLogging struct{}

func (l *MiddlewareLogging) Call(queue string, message *Msg, next func() bool) (acknowledge bool) {
	prefix := fmt.Sprint(queue, " JID-", message.Jid())

	start := time.Now()
	Logger.Infof("%s start", prefix)
	Logger.Infof("%s args: %s", prefix, message.Args().ToJson())

	defer func() {
		if e := recover(); e != nil {
			Logger.Infof("%s fail: %s", prefix, time.Since(start))
			buf := make([]byte, 4096)
			buf = buf[:runtime.Stack(buf, false)]
			Logger.Infof("%s error: %v\n%s", prefix, e, buf)

			panic(e)
		}
	}()

	acknowledge = next()

	Logger.Infof("%s done: %s", prefix, time.Since(start))
	return
}
