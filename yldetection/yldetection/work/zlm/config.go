package zlm

type MediaT struct {
	Secret  string
	RESTFUL string
}

type Config struct {
	Media MediaT
}

var config = Config{
	Media: MediaT{
		RESTFUL: "http://127.0.0.1:40080",
		// RESTFUL: "http://192.168.3.99:8080",
		Secret: "0UE3IybhwgNkjPaQkZDCvmxVg6uNfCVz",
	},
}
