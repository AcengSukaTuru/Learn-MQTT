package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	// Setup koneksi ke broker MQTT publik
	opts := mqtt.NewClientOptions()
	opts.AddBroker("tcp://broker.hivemq.com:1883")

	// Buat client ID yang unik berdasarkan timestamp
	opts.SetClientID(fmt.Sprintf("vito_sub_%d", time.Now().Unix()))

	// Tentuin apa yang harus dilakukan pas dapet pesan
	opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
		fmt.Printf("\n📬 %s\n└─ %s\n\n:> ", msg.Topic(), msg.Payload())
	})

	// Nyambung ke broker
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("Gagal konek ke broker:", token.Error())
	}
	defer client.Disconnect(250)
	fmt.Println("✓ Berhasil nyambung ke Broker HiveMQ!")

	// Subscribe ke topic tertentu
	topik := "solu/vito/notif"
	if token := client.Subscribe(topik, 1, nil); token.Wait() && token.Error() != nil {
		log.Fatal("Gagal subscribe:", token.Error())
	}
	fmt.Printf("📻 Udah subscribe ke: %s\n", topik)
	fmt.Println("⏳ Nunggu pesan masuk... (Tekan CTRL+C buat berhenti)")

	// program jalan
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c

	fmt.Println("\n\nBye! 👋")
}
