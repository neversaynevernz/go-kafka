//package go_kafka

package main

import (
	"context"
	"fmt"
	"github.com/segmentio/kafka-go"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var (
	reader *kafka.Reader
	topic  = "user_click"
)

// 生产消息
func writeKafka(ctx context.Context) {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP("127.0.0.1:9092"), // broker 单机演示
		Topic:                  topic,                       // 一种业务日志
		Balancer:               &kafka.Hash{},               // 选择 partition 方式
		WriteTimeout:           1 * time.Second,
		RequiredAcks:           kafka.RequireNone,
		AllowAutoTopicCreation: true,
	}
	defer writer.Close()

	for i := 0; i < 3; i++ {
		if err := writer.WriteMessages(ctx,
			kafka.Message{Key: []byte("1"), Value: []byte("Cross")},
			kafka.Message{Key: []byte("2"), Value: []byte("Fire")},
			kafka.Message{Key: []byte("3"), Value: []byte("Desert")},
			kafka.Message{Key: []byte("1"), Value: []byte("Eagel")},
		); err != nil {
			if err == kafka.UnknownTopicOrPartition {
				time.Sleep(500 * time.Millisecond)
				fmt.Println("Leader not available")
				continue
			} else {
				fmt.Println("Error during writing:", err)
			}
		} else {
			break
		}
	}
}

// 消费消息
func readKafka(ctx context.Context) {
	reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{"127.0.0.1:9092"},
		Topic:          topic,
		CommitInterval: time.Second,
		GroupID:        "rec_team",
		StartOffset:    kafka.FirstOffset,
	})

	// 进程关闭 无法执行 defer

	for {
		message, err := reader.ReadMessage(ctx)
		if err != nil {
			fmt.Println("Error during read:", err)
			break
		}
		fmt.Println(string(message.Value))
	}
}

// 需要监听信息2和15 当收到信号时关闭reader
func listenSignal() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGQUIT, syscall.SIGTERM)
	sig := <-c
	fmt.Println("Got signal:", sig)

	if reader != nil {
		reader.Close()
	}
	os.Exit(0)
}

func main() {
	ctx := context.Background()
	//writeKafka(ctx)

	go listenSignal()
	readKafka(ctx)
}
