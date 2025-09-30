package loadbalancer

var backends = []string{
	"http://service1-instance1:8081",
	"http://service1-instance2:8082",
}

var counter int

func GetNextBackend() string {
	backend := backends[counter%len(backends)]
	counter++
	return backend
}
