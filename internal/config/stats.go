package config

func CountByMethod(endpoints []EndpointConfig) map[string]int {
	result := map[string]int{}

	for _, endpoint := range endpoints {
		switch endpoint.Method {
		case "GET", "POST", "DELETE", "PUT", "PATCH", "HEAD", "OPTIONS":
			{
				result[endpoint.Method]++

			}
		}
	}

	return result
}
