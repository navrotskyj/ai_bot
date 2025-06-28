package providers

import "time"

func Schedule(what func(), delay time.Duration) chan struct{} {
	stop := make(chan struct{})

	go func() {
		select {
		case <-time.After(delay):
			what()
		case <-stop:
			return
		}
	}()

	return stop
}
