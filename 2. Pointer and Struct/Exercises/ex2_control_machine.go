// Remote Controlled Car
// Gholi recently bought a remote-controlled car. Since he is passionate about programming,
// he wants to write some functions for his toy car and needs your help.
//
// What you need to implement:
//
// 1. Struct: Car
//    - The struct should have two fields: 'speed' and 'battery'.
//    - Both fields must be unexported (start with lowercase letters).
//
// 2. Function: NewCar
//    - Takes the speed and battery level as inputs.
//    - Returns a pointer to a Car instance.
//
// 3. Function: GetSpeed
//    - Returns the speed of the given Car.
//
// 4. Function: GetBattery
//    - Returns the battery level of the given Car.
//
// 5. Function: ChargeCar
//    - Takes a Car and the number of minutes it has been charging.
//    - For every 2 minutes of charging, the battery increases by 1%.
//    - The battery level cannot exceed 100%.
//    - Example: If the car is charged for 13 minutes, its battery increases by 6%.
//
// 6. Function: TryFinish
//    - Takes a Car and a distance in meters.
//    - For every 2 meters the car travels, 1% of battery is consumed.
//    - If the battery level is sufficient to cover the distance:
//         * Decrease the battery accordingly.
//         * Return the time (in seconds) it takes to travel that distance as a string
//           formatted to two decimal places.
//      Otherwise:
//         * Set the battery to 0.
//         * Return an empty string.
//
// Assumptions:
// - Battery level will always be ≤ 100.
// - Speed is given in meters per second.
// - Distance is given in meters.


package main

import (
	"fmt"
)

type Car struct {
	speed   int
	battery int
}

func NewCar(speed, battery int) *Car {
	return &Car{
		speed:   speed,
		battery: battery,
	}
}

func GetSpeed(car *Car) int {
	return car.speed
}

func GetBattery(car *Car) int {
	return car.battery
}

func ChargeCar(car *Car, minutes int) {
	increase := minutes / 2
	car.battery += increase
	if car.battery > 100 {
		car.battery = 100
	}
}

func TryFinish(car *Car, distance int) string {
	requiredBattery := distance / 2
	if requiredBattery > car.battery {
		car.battery = 0
		return ""
	}
	car.battery -= requiredBattery
	time := float64(distance) / float64(car.speed)
	return fmt.Sprintf("%.2f", time)
}