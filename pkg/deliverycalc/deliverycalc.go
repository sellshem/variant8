// Package deliverycalc предоставляет функции для расчета стоимости доставки.
package deliverycalc

import "fmt"

// DeliveryCost вычисляет стоимость доставки.
// Принимает:
//   - length, width, height — размеры посылки в см
//   - divisor — коэффициент для расчета объемного веса
//   - weight — фактический вес посылки в кг
//   - pricePerKg — стоимость доставки за кг
//
// Возвращает:
//   - float64 — стоимость доставки
//   - error — если входные данные некорректны
func DeliveryCost(length, width, height, divisor, weight, pricePerKg float64) (float64, error) {
	if length <= 0 || width <= 0 || height <= 0 {
		return 0, fmt.Errorf("dimensions must be positive")
	}
	if divisor <= 0 {
		return 0, fmt.Errorf("divisor must be greater than zero")
	}
	if weight <= 0 || pricePerKg <= 0 {
		return 0, fmt.Errorf("weight and price must be positive")
	}

	volumeWeight := (length * width * height) / divisor

	chargeableWeight := weight
	if volumeWeight > weight {
		chargeableWeight = volumeWeight
	}

	return chargeableWeight * pricePerKg, nil
}

// ApplyRemoteAreaFee добавляет надбавку за удаленный регион.
// Принимает:
//   - cost — указатель на стоимость доставки
//   - fee — сумма надбавки
//
// Возвращает ошибку, если указатель nil или fee отрицательный
func ApplyRemoteAreaFee(cost *float64, fee float64) error {
	if cost == nil {
		return fmt.Errorf("cost pointer is nil")
	}
	if fee < 0 {
		return fmt.Errorf("fee cannot be negative")
	}

	*cost += fee
	return nil
}

// FormatDeliveryReport формирует строку отчёта по доставке.
// Принимает:
//   - city — город доставки
//   - weight — вес посылки в кг
//   - cost — итоговая стоимость
//
// Возвращает:
//   - string — форматированная строка отчёта
//   - error — если входные данные некорректны
func FormatDeliveryReport(city string, weight, cost float64) (string, error) {
	if city == "" {
		return "", fmt.Errorf("city cannot be empty")
	}
	if weight <= 0 || cost <= 0 {
		return "", fmt.Errorf("weight and cost must be positive")
	}

	return fmt.Sprintf(
		"Delivery to %s\nWeight: %.2f kg\nTotal cost: %.2f USD\n",
		city, weight, cost,
	), nil
}
