package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Конфигурация системы
type Config struct {
	I2SMode   string `json:"i2s_mode"`   // "pll" или "ext"
	MCLKMult  int    `json:"mclk_mult"`  // 256, 512, 1024
	ActiveSvc string `json:"active_svc"` // "qobuz", "spotify", "mpd", "airplay"
	Volume    int    `json:"volume"`     // 0-100
	Output    string `json:"output"`     // "usb" или "i2s"
}

var (
	configMutex sync.RWMutex
	currentConfig Config
	statusCache   SystemStatus
	cacheMutex    sync.RWMutex
)

type SystemStatus struct {
	Timestamp    int64   `json:"timestamp"`
	Uptime       string  `json:"uptime"`
	CPUTemp      float64 `json:"cpu_temp"`
	CPUUsage     float64 `json:"cpu_usage"`
	MemoryUsed   int     `json:"memory_used"`
	MemoryTotal  int     `json:"memory_total"`
	ActivePlayer string  `json:"active_player"`
	IsPlaying    bool    `json:"is_playing"`
	Volume       int     `json:"volume"`
	OutputDevice string  `json:"output_device"`
	I2SMode      string  `json:"i2s_mode"`
	MCLK         int     `json:"mclk"`
	NetworkIP    string  `json:"network_ip"`
}

func init() {
	loadConfig()
	go monitorSystem()
}

// Загрузка конфигурации из файлов
func loadConfig() {
	configMutex.Lock()
	defer configMutex.Unlock()

	// Чтение режима I2S
	if data, err := ioutil.ReadFile("/etc/i2s.conf"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "mode=") {
				currentConfig.I2SMode = strings.TrimPrefix(line, "mode=")
			}
			if strings.HasPrefix(line, "mclk=") {
				val, _ := strconv.Atoi(strings.TrimPrefix(line, "mclk="))
				currentConfig.MCLKMult = val
			}
		}
	} else {
		currentConfig.I2SMode = "pll"
		currentConfig.MCLKMult = 512
	}

	// Определение активного сервиса
	currentConfig.ActiveSvc = detectActiveService()
	
	// Чтение громкости
	currentConfig.Volume = getVolume()
	
	// Определение вывода
	currentConfig.Output = detectOutput()
}

func detectActiveService() string {
	services := []string{"qobuz-connect", "spotify-connect", "mpd", "shairport-sync"}
	for _, svc := range services {
		cmd := exec.Command("pidof", svc)
		if err := cmd.Run(); err == nil {
			return svc
		}
	}
	return "none"
}

func getVolume() int {
	cmd := exec.Command("amixer", "get", "Master")
	out, err := cmd.Output()
	if err != nil {
		return 50
	}
	// Парсинг вывода amixer (упрощенно)
	str := string(out)
	start := strings.Index(str, "[")
	end := strings.Index(str, "]")
	if start != -1 && end != -1 && end > start {
		valStr := str[start+1 : end]
		valStr = strings.TrimSuffix(valStr, "%")
		val, err := strconv.Atoi(valStr)
		if err == nil {
			return val
		}
	}
	return 50
}

func detectOutput() string {
	// Проверка наличия USB аудио устройства
	if _, err := os.Stat("/proc/asound/USB"); err == nil {
		// Логика определения активного вывода может быть сложнее
		// Для примера считаем, что если есть USB, он приоритетен, или читаем конфиг
		return "usb" 
	}
	return "i2s"
}

// Мониторинг системы в фоне
func monitorSystem() {
	ticker := time.NewTicker(2 * time.Second)
	for range ticker.C {
		updateStatus()
	}
}

func updateStatus() {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	// Uptime
	data, _ := ioutil.ReadFile("/proc/uptime")
	if len(data) > 0 {
		fields := strings.Fields(string(data))
		if len(fields) > 0 {
			sec, _ := strconv.ParseFloat(fields[0], 64)
			h := int(sec) / 3600
			m := (int(sec) % 3600) / 60
			statusCache.Uptime = fmt.Sprintf("%dh %dm", h, m)
		}
	}

	// Температура CPU (специфично для RV1106, путь может отличаться)
	if tempData, err := ioutil.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		temp, _ := strconv.Atoi(strings.TrimSpace(string(tempData)))
		statusCache.CPUTemp = float64(temp) / 1000.0
	}

	// Память
	if memData, err := ioutil.ReadFile("/proc/meminfo"); err == nil {
		lines := strings.Split(string(memData), "\n")
		var total, available int
		for _, line := range lines {
			if strings.HasPrefix(line, "MemTotal:") {
				fmt.Sscanf(line, "MemTotal: %d kB", &total)
			}
			if strings.HasPrefix(line, "MemAvailable:") {
				fmt.Sscanf(line, "MemAvailable: %d kB", &available)
			}
		}
		statusCache.MemoryTotal = total / 1024
		statusCache.MemoryUsed = (total - available) / 1024
	}

	// Статус плеера
	configMutex.RLock()
	statusCache.ActivePlayer = currentConfig.ActiveSvc
	statusCache.Volume = currentConfig.Volume
	statusCache.I2SMode = currentConfig.I2SMode
	statusCache.MCLK = currentConfig.MCLKMult
	statusCache.OutputDevice = currentConfig.Output
	configMutex.RUnlock()

	statusCache.IsPlaying = isPlaying(statusCache.ActivePlayer)
	statusCache.Timestamp = time.Now().Unix()
	
	// IP адрес
	if ip, err := getLocalIP(); err == nil {
		statusCache.NetworkIP = ip
	}
}

func isPlaying(service string) bool {
	// Логика проверки статуса воспроизведения для каждого сервиса
	// Для MPD: mpd status | grep state
	// Для Spotify/Qobuz: проверка через API или dbus, пока заглушка
	if service == "mpd" {
		cmd := exec.Command("mpc", "status")
		out, err := cmd.Output()
		if err == nil && strings.Contains(string(out), "[playing]") {
			return true
		}
	}
	// Упрощенно считаем, что если процесс есть, то он активен (требует доработки под конкретные демоны)
	return false 
}

func getLocalIP() (string, error) {
	cmd := exec.Command("hostname", "-I")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// --- HTTP Handlers ---

func handleStatus(w http.ResponseWriter, r *http.Request) {
	cacheMutex.RLock()
	data := statusCache
	cacheMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func handleVolume(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Value int `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Value < 0 || req.Value > 100 {
		http.Error(w, "Volume out of range", http.StatusBadRequest)
		return
	}

	// Выполнение amixer
	cmd := exec.Command("amixer", "set", "Master", fmt.Sprintf("%d%%", req.Value))
	if err := cmd.Run(); err != nil {
		log.Printf("Error setting volume: %v", err)
		http.Error(w, "Failed to set volume", http.StatusInternalServerError)
		return
	}

	configMutex.Lock()
	currentConfig.Volume = req.Value
	configMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleService(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Service string `json:"service"`
		Action  string `json:"action"` // "start", "stop"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Маппинг имен сервисов на имена процессов/скриптов
	serviceMap := map[string]string{
		"qobuz":   "qobuz-connect",
		"spotify": "spotify-connect",
		"mpd":     "mpd",
		"airplay": "shairport-sync",
	}

	targetProc, ok := serviceMap[req.Service]
	if !ok {
		http.Error(w, "Unknown service", http.StatusBadRequest)
		return
	}

	// Логика переключения (аналог handle_service.php)
	// 1. Остановить все остальные
	// 2. Запустить нужный
	// В реальной реализации здесь будет сложная логика остановки/запуска
	
	cmd := exec.Command("/etc/init.d/" + targetProc, req.Action)
	if err := cmd.Run(); err != nil {
		// Фолбэк на direct execution если init скрипта нет
		if req.Action == "start" {
			// Запуск бинарника напрямую (пути нужно уточнить)
			log.Printf("Trying direct start for %s", targetProc)
		}
	}

	// Обновление кэша
	go func() {
		time.Sleep(1 * time.Second)
		configMutex.Lock()
		currentConfig.ActiveSvc = detectActiveService()
		configMutex.Unlock()
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": req.Service})
}

func handleI2S(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Mode  string `json:"mode"`  // "pll" or "ext"
		MCLK  int    `json:"mclk"`  // 256, 512, 1024
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Логика переключения MCLK (аналог i2s.php)
	// Запись в sysfs для PLL
	if req.Mode == "pll" {
		path := "/sys/devices/platform/ffae0000.i2s/mclk_multiplier" // Путь нужно проверить под RV1106
		if err := ioutil.WriteFile(path, []byte(strconv.Itoa(req.MCLK)), 0644); err != nil {
			log.Printf("Error writing to sysfs: %v", err)
			// Возможно потребуется запуск скрипта
		}
	} else if req.Mode == "ext" {
		// Для EXT режима требуется перезагрузка и смена DTB
		// Здесь мы только сохраняем конфиг, а скрипт обновления DTB вызывается отдельно
		log.Println("EXT mode selected. DTB update required on next boot.")
		// Вызов скрипта подготовки к перезагрузке
		exec.Command("/opt/prepare_ext_boot.sh", strconv.Itoa(req.MCLK)).Run()
	}

	// Сохранение в конфиг
	configMutex.Lock()
	currentConfig.I2SMode = req.Mode
	currentConfig.MCLKMult = req.MCLK
	saveConfigToFile()
	configMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func saveConfigToFile() {
	content := fmt.Sprintf("mode=%s\nmclk=%d\n", currentConfig.I2SMode, currentConfig.MCLKMult)
	ioutil.WriteFile("/etc/i2s.conf", []byte(content), 0644)
}

func handleReboot(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Асинхронный ребут, чтобы успеть отдать ответ
	go func() {
		time.Sleep(1 * time.Second)
		cmd := exec.Command("reboot")
		cmd.Run()
	}()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "rebooting"})
}

func main() {
	// Статические файлы (веб-интерфейс)
	fs := http.FileServer(http.Dir("/var/www/html"))
	http.Handle("/", fs)

	// API Endpoints
	http.HandleFunc("/api/status", handleStatus)
	http.HandleFunc("/api/volume", handleVolume)
	http.HandleFunc("/api/service", handleService)
	http.HandleFunc("/api/i2s", handleI2S)
	http.HandleFunc("/api/reboot", handleReboot)

	port := ":80"
	log.Printf("Starting PureFox Daemon on port %s", port)
	log.Printf("Serving web interface from /var/www/html")
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
