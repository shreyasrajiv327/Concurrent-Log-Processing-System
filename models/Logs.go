package models

type Log struct {
	ID       int
	Level    string
	Message  string
	Duration int // milliseconds
}

type Result struct {
	LogID       int
	WorkerID    int
	Level       string
	Success     bool
	ProcessTime int
}

func GetLogs() []Log {
	return []Log{
		{1, "INFO", "User login successful", 120},
		{2, "ERROR", "Database connection timeout", 450},
		{3, "WARN", "API response time exceeded threshold", 300},
		{4, "INFO", "Payment processed successfully", 180},
		{5, "ERROR", "Failed to connect to Redis", 520},
		{6, "INFO", "New user registered", 100},
		{7, "WARN", "Disk usage reached 85 percent", 250},
		{8, "ERROR", "Payment gateway returned 500", 600},
		{9, "INFO", "Order created successfully", 150},
		{10, "WARN", "High memory utilization detected", 350},
		{11, "INFO", "User profile updated", 90},
		{12, "ERROR", "Authentication service unavailable", 700},
		{13, "INFO", "Email notification sent", 130},
		{14, "WARN", "Request rate approaching limit", 280},
		{15, "ERROR", "Failed to execute database query", 480},
		{16, "INFO", "Session terminated successfully", 110},
		{17, "WARN", "CPU utilization above 80 percent", 320},
		{18, "ERROR", "External API request failed", 550},
		{19, "INFO", "File uploaded successfully", 200},
		{20, "WARN", "Unusual traffic pattern detected", 400},
	}
}
