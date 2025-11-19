package main

func main() {
	routes := SetupRoutes()
	server := NewServer(":8080", routes)
	server.Start()
}
