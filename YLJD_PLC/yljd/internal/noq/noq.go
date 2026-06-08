package noq

import (
	"context"
	"errors"

	"github.com/hashicorp/go-multierror"
)

type pub struct {
	channelID string
	obj       interface{}
	result    chan<- error
	ctx       context.Context
}

type sub struct {
	channelID string
	ch        chan Message
	done      chan<- struct{}
}

type unsub struct {
	channelID string
	ch        chan Message
	done      chan<- struct{}
}

type Noqueue struct {
	channels  map[string][]chan Message
	pubChan   chan pub
	subChan   chan sub
	unsubChan chan unsub
	closeChan chan chan struct{}
}

type Message struct {
	Obj    interface{}
	Result chan<- error
}

var (
	ErrTimedOut     = errors.New("timed out")
	ErrNotDelivered = errors.New("not delivered")
)

func NewNoqueue() *Noqueue {
	noqueue := &Noqueue{
		channels: make(map[string][]chan Message),
		pubChan:  make(chan pub, 4000),
		// pubChan:   make(chan pub, 10000),
		subChan:   make(chan sub, 0),
		unsubChan: make(chan unsub, 0),
		closeChan: make(chan chan struct{}, 0),
	}

	go noqueue.run()

	return noqueue
}

func (noqueue *Noqueue) waitFor(msg pub, errChan chan error, count int) {
	var resErr error
	for i := 0; i < count; i++ {
		select {
		case <-msg.ctx.Done():
			msg.result <- ErrTimedOut
			return
		case err := <-errChan:
			if err != nil {
				resErr = multierror.Append(resErr, err)
			}
		}
	}

	close(errChan)

	if resErr != nil {
		msg.result <- multierror.Flatten(resErr)
	} else {
		msg.result <- nil
	}
}

func (noqueue *Noqueue) run() {
exit:
	for {
		select {
		case msg := <-noqueue.pubChan:
			channel, ok := noqueue.channels[msg.channelID]
			if ok && len(channel) > 1 {
				count := len(channel)
				errChan := make(chan error, count)
				pubMsg := Message{
					Obj:    msg.obj,
					Result: errChan,
				}
				for _, channelSub := range channel {
					channelSub <- pubMsg
				}
				go noqueue.waitFor(msg, errChan, count)
			} else if ok && len(channel) == 1 {
				channel[0] <- Message{
					Obj:    msg.obj,
					Result: msg.result,
				}
			} else {
				msg.result <- ErrNotDelivered
			}
		case msg := <-noqueue.subChan:
			channel, _ := noqueue.channels[msg.channelID]
			noqueue.channels[msg.channelID] = append(channel, msg.ch)
			close(msg.done)
		case msg := <-noqueue.unsubChan:
			channel, ok := noqueue.channels[msg.channelID]
			if ok {
				for i, ch := range channel {
					if ch != msg.ch {
						continue
					}
					lastIdx := len(channel) - 1
					channel[i] = channel[lastIdx]
					channel[lastIdx] = nil
					noqueue.channels[msg.channelID] = channel[:lastIdx]
					break
				}
			}
			close(msg.ch)
			close(msg.done)
		case closed := <-noqueue.closeChan:
			defer close(closed)
			break exit
		}
	}

	// TODO: Handle pub,sub,unsub chan shutdown with a semaphore

	// Close subscribers
	for _, channel := range noqueue.channels {
		for _, ch := range channel {
			close(ch)
		}
	}
	noqueue.channels = nil
}

func (noqueue *Noqueue) Close() {
	closed := make(chan struct{})
	noqueue.closeChan <- closed
	<-closed
}

func (noqueue *Noqueue) Publish(ctx context.Context, channelID string, obj interface{}) error {
	result := noqueue.NonBlockingPublish(ctx, channelID, obj)
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ErrTimedOut
	}
}

func (noqueue *Noqueue) NonBlockingPublish(ctx context.Context, channelID string, obj interface{}) <-chan error {
	result := make(chan error, 1)
	noqueue.pubChan <- pub{
		channelID: channelID,
		obj:       obj,
		result:    result,
		ctx:       ctx,
	}
	return result
}

func (noqueue *Noqueue) Subscribe(channelID string) chan Message {
	msgChan := make(chan Message, 10)
	done := make(chan struct{}, 0)
	noqueue.subChan <- sub{
		channelID: channelID,
		ch:        msgChan,
		done:      done,
	}
	<-done
	return msgChan
}

func (noqueue *Noqueue) Unsubscribe(channelID string, ch chan Message) chan struct{} {
	done := make(chan struct{}, 0)
	noqueue.unsubChan <- unsub{
		channelID: channelID,
		ch:        ch,
		done:      done,
	}

	return done
}
