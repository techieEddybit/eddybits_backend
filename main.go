package main

import (
	"context"
	// "crypto/tls"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/techieEddybit/eddybits_backend/database"
	"github.com/techieEddybit/eddybits_backend/routes"
)

// var messagePubHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {
// 	fmt.Printf("Received message: %s from topic: %s\n", msg.Payload(), msg.Topic())
// }

// var connectHandler mqtt.OnConnectHandler = func(client mqtt.Client) {
// 	fmt.Println("Connected")
// }

// var connectLostHandler mqtt.ConnectionLostHandler = func(client mqtt.Client, err error) {
// 	fmt.Printf("Connection lost: %v\n", err)
// }

// func subscribe(client mqtt.Client) {
// 	topic := "topic/test"
// 	fmt.Printf("Subscribing to topic: %s\n", topic)
// 	token := client.Subscribe(topic, 1, nil)
// 	token.Wait()
// 	if token.Error() != nil {
// 		fmt.Printf("Failed to subscribe to topic: %s\n", topic)
// 		panic(token.Error())
// 	}
// 	fmt.Printf("Subscribed to topic: %s\n", topic)
// }

func publish(client mqtt.Client) {
	num := 10
	fmt.Printf("Publishing %d messages to topic/test\n", num)
	for i := 0; i < num; i++ {
		text := fmt.Sprintf("Message %d", i)
		fmt.Printf("Publishing: %s\n", text)
		token := client.Publish("topic/test", 0, false, text)
		token.Wait()
		if token.Error() != nil {
			fmt.Printf("Failed to publish to topic/test\n")
			panic(token.Error())
		}
		time.Sleep(time.Second)
	}
	fmt.Println("Finished publishing messages")
}

func main() {
	fmt.Println("Initializing MongoDB...")
	database.InitMongoDB()
	fmt.Println("MongoDB initialized.")

	port := os.Getenv("PORT")
	fmt.Printf("PORT env value: %s\n", port)
	if port == "" {
		port = "8080"
		fmt.Println("PORT not set, using default 8080")
	}

	config := cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"content-type", "authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	fmt.Println("Setting up Gin router...")
	router := gin.Default()
	router.Use(cors.New(config))
	router.Use(gin.Logger())

	router.GET("/", func(c *gin.Context) {
		fmt.Println("Received request on /")
		c.String(200, "Go Backend is Live.")
	})

	fmt.Println("Registering all routes...")
	routes.AllRoutes(router)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		fmt.Printf("Server starting on port %s...\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server failed to start: %v\n", err)
		}
	}()

	// --- MQTT Integration ---
	// go func() {

	// 	fmt.Println("Starting MQTT integration...")
	// 	cluster_url := os.Getenv("MQTT_CLUSTER_URL")
	// 	client_name := os.Getenv("MQTT_CLIENT_NAME")
	// 	username := os.Getenv("MQTT_USERNAME")
	// 	password := os.Getenv("MQTT_PASSWORD")

	// 	fmt.Printf("MQTT_CLUSTER_URL: %s\n", cluster_url)
	// 	fmt.Printf("MQTT_CLIENT_NAME: %s\n", client_name)
	// 	fmt.Printf("MQTT_USERNAME: %s\n", username)
	// 	fmt.Printf("MQTT_PASSWORD: %s\n", password)

	// 	var broker = cluster_url
	// 	var mqttPort = 8883
	// 	fmt.Printf("Connecting to broker: tls://%s:%d\n", broker, mqttPort)
	// 	opts := mqtt.NewClientOptions()
	// 	opts.AddBroker(fmt.Sprintf("tls://%s:%d", broker, mqttPort)) // <-- use TLS
	// 	opts.SetClientID(client_name)
	// 	opts.SetUsername(username)
	// 	opts.SetPassword(password)
	// 	opts.SetDefaultPublishHandler(messagePubHandler)
	// 	opts.OnConnect = connectHandler
	// 	opts.OnConnectionLost = connectLostHandler
	// 	tlsConfig := &tls.Config{
	// 		InsecureSkipVerify: true,
	// 	}
	// 	opts.SetTLSConfig(tlsConfig)

	// 	client := mqtt.NewClient(opts)
	// 	fmt.Println("Connecting to MQTT broker...")
	// 	if token := client.Connect(); token.Wait() && token.Error() != nil {
	// 		fmt.Printf("MQTT connection failed: %v\n", token.Error())
	// 		return
	// 	}
	// 	fmt.Println("MQTT connected successfully.")
	// 	subscribe(client)
	// 	publish(client)
	// 	client.Disconnect(250)
	// 	fmt.Println("MQTT client disconnected")
	// }()
	// --- End MQTT Integration ---

	fmt.Println("Waiting for termination signal (SIGINT/SIGTERM)...")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}

	fmt.Println("Disconnecting MongoDB...")
	database.DisconnectMongoDB()
	fmt.Println("MongoDB disconnected.")

	fmt.Println("Server exited")
}
