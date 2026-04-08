package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	// Setup koneksi ke broker MQTT
	opts := mqtt.NewClientOptions()
	opts.AddBroker("tcp://broker.hivemq.com:1883")
	opts.SetClientID(fmt.Sprintf("vito_pub_%d", time.Now().Unix()))

	// Coba nyambung ke broker
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("Gagal konek ke broker:", token.Error())
	}
	defer client.Disconnect(250)
	fmt.Println("✓ Berhasil nyambung ke Broker HiveMQ!")

	topik := "solu/vito/notif"
	reader := bufio.NewReader(os.Stdin)

	// Looping publish pesan
	fmt.Println("\nMulai ngetik pesan buat dikirim...")
	for {
		fmt.Print("Pesan (atau 'exit' buat keluar): ")
		pesan, _ := reader.ReadString('\n')
		pesan = strings.TrimSpace(pesan)

		if pesan == "exit" {
			break
		}

		if pesan == "" {
			continue
		}

		// Kirim pesan ke topic
		token := client.Publish(topik, 1, false, pesan)
		token.Wait()
		fmt.Println("✓ Pesan terkirim!")
	}

	fmt.Println("Udah, sampai ketemu!")
}
