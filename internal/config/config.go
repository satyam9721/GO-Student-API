package config  

type HTTPServer struct {
	Add string
}

type Config struct 
{

ENV string `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
StoragePath string `yaml:"storage_path"  env-required:"true"`
HTTPServer  `yaml:"http_server"`

}

func MustLoad() *Config {
	var configPath string

	configPath = os.Getenv("CONFIG_PATH")

	if configPath == "" { 
		flag := flag.String("config", "", "Path to the config file")
		flag.Parse()
		configPath = *flag

		if configPath == "" {
			log.Fatal("Config path is required.PATH is not set")
	}
}
if _,err := os.Stat(configPath); os.IsNotExist(err) { 
	log.Fatalf("config file does not exist at path: %s",configPath)
}
var cfg Config
err := cleanenv.ReadConfig(configPath, &cfg)

if err != nil {
	log.Fatalf("can not read config file: %s",err.Error())
}

return &cfg;

}