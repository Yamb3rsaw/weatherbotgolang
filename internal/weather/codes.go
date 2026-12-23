package weather

func DescribeWEatherCode(wCode int) string {
	switch wCode {
	case 0:
		return "Ясно"
	case 1, 2:
		return "Небольшая облачность"
	case 3:
		return "Пасмурно"
	case 45, 48:
		return "Туман"
	case 51, 53, 55:
		return "Морось"
	case 56, 57:
		return "Ледяная морось"
	case 61, 63:
		return "Слабый дождь"
	case 65:
		return "Дождь"
	case 66, 67:
		return "Ледяной дождь"
	case 71, 73:
		return "Слабый снег"
	case 75, 77:
		return "Снег"
	case 80, 81, 82:
		return "Ливень"
	case 85, 86:
		return "Снегопад"
	case 95:
		return "Гроза"
	case 96, 99:
		return "Гроза с градом"
	default:
		return "Неизвестная погода"
	}
}
