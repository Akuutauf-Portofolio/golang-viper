package belajar_go_lang_viper

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

// implementasi membuat object viper baru
func TestViper(t *testing.T) {
	// membuat object viper baru
	// menggunakan pointer
	var config *viper.Viper = viper.New()

	// membandingkan pengujian dengan assert
	assert.NotNil(t, config)
}

// implementasi json viper
func TestJSONViper(t *testing.T) {
	// membuat object viper baru (pointer)
	var config *viper.Viper = viper.New()

	// menentukan konfigurasi yang dituju
	config.SetConfigName("config") // nama file
	config.SetConfigType("json") // ekstensi file (json)
	config.AddConfigPath(".") // path pada folder yang sama

	// membaca konfigurasi dari informasi yang sudah ditambahkan
	err := config.ReadInConfig() // mereturn error

	// membandingkan pengujian dengan assert
	assert.Nil(t, err) // kalau error berarti gagal untuk mambaca konfigurasinya

	// membaca konfigurasi dengan melakukan perbandingan dengan assert
	assert.Equal(t, "belajar-go-lang-viper", config.GetString("app.name"))
	assert.Equal(t, "Taufik Hidayat", config.GetString("app.author"))
	assert.Equal(t, "localhost", config.GetString("database.host"))
	assert.Equal(t, 3306, config.GetInt("database.port"))
	assert.Equal(t, true, config.GetBool("database.show_sql"))
}

// implementasi yaml viper
func TestYamlViper(t *testing.T) {
	// membuat object viper baru (pointer)
	var config *viper.Viper = viper.New()

	// menentukan konfigurasi yang dituju

	// # cara 1
	// config.SetConfigName("config") // nama file
	// config.SetConfigType("yaml") // ekstensi file (yaml)

	// # cara 2
	config.SetConfigFile("config.yaml")

	config.AddConfigPath(".") // path pada folder yang sama

	// membaca konfigurasi dari informasi yang sudah ditambahkan
	err := config.ReadInConfig() // mereturn error

	// membandingkan pengujian dengan assert
	assert.Nil(t, err) // kalau error berarti gagal untuk mambaca konfigurasinya

	// membaca konfigurasi dengan melakukan perbandingan dengan assert
	assert.Equal(t, "belajar-go-lang-viper", config.GetString("app.name"))
	assert.Equal(t, "Taufik Hidayat", config.GetString("app.author"))
	assert.Equal(t, "localhost", config.GetString("database.host"))
	assert.Equal(t, 3306, config.GetInt("database.port"))
	assert.Equal(t, true, config.GetBool("database.show_sql"))
}

// implementasi env viper
func TestEnvViper(t *testing.T) {
	// membuat object viper baru (pointer)
	var config *viper.Viper = viper.New()

	// menentukan konfigurasi yang dituju
	config.SetConfigFile("config.env")

	config.AddConfigPath(".") // path pada folder yang sama

	// membaca konfigurasi dari informasi yang sudah ditambahkan
	err := config.ReadInConfig() // mereturn error

	// membandingkan pengujian dengan assert
	assert.Nil(t, err) // kalau error berarti gagal untuk mambaca konfigurasinya

	// membaca konfigurasi dengan melakukan perbandingan dengan assert
	assert.Equal(t, "belajar-go-lang-viper", config.GetString("APP_NAME"))
	assert.Equal(t, "Taufik Hidayat", config.GetString("APP_AUTHOR"))
	assert.Equal(t, "localhost", config.GetString("DATABASE_HOST"))
	assert.Equal(t, 3306, config.GetInt("DATABASE_PORT"))
	assert.Equal(t, true, config.GetBool("DATABASE_SHOW_SQL"))
}

// implementasi environment variable (sistem operasi) viper
func TestEnvVariableViper(t *testing.T) {
	// membuat object viper baru (pointer)
	var config *viper.Viper = viper.New()

	// menentukan konfigurasi yang dituju
	config.SetConfigFile("config.env")
	config.AddConfigPath(".") // path pada folder yang sama

	// untuk membaca dari environment variable sistem operasi
	config.AutomaticEnv()

	// membaca konfigurasi dari informasi yang sudah ditambahkan
	err := config.ReadInConfig() // mereturn error

	// membandingkan pengujian dengan assert
	assert.Nil(t, err) // kalau error berarti gagal untuk mambaca konfigurasinya

	// membaca konfigurasi dengan melakukan perbandingan dengan assert
	assert.Equal(t, "belajar-go-lang-viper", config.GetString("APP_NAME"))
	assert.Equal(t, "Taufik Hidayat", config.GetString("APP_AUTHOR"))
	assert.Equal(t, "localhost", config.GetString("DATABASE_HOST"))
	assert.Equal(t, 3306, config.GetInt("DATABASE_PORT"))
	assert.Equal(t, true, config.GetBool("DATABASE_SHOW_SQL"))

	// menambahkan assert lagi untuk membandingkan isi dari environment variabel pada sistem operasi kita
	assert.Equal(t, "User", config.GetString("USERNAME"))
}