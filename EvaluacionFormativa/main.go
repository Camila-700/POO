package main

import (
	"fmt"
	"time"
)

// BLOQUE 1: ESTRUCTURA MEDICINE

type Medicine struct {
	name            string
	manufacturer    string
	manufactureDate string
	shelfLife       int
}

// BLOQUE 2: GETTERS DE MEDICINE

func (m Medicine) GetName() string {
	return m.name
}

func (m Medicine) GetManufacturer() string {
	return m.manufacturer
}

func (m Medicine) GetManufactureDate() string {
	return m.manufactureDate
}

func (m Medicine) GetShelfLife() int {
	return m.shelfLife
}

// BLOQUE 3: SETTERS DE MEDICINE

func (m *Medicine) SetName(name string) error {
	if name == "" {
		return fmt.Errorf("el nombre no puede estar vacío")
	}

	m.name = name
	return nil
}

func (m *Medicine) SetManufacturer(manufacturer string) error {
	if manufacturer == "" {
		return fmt.Errorf("el fabricante no puede estar vacío")
	}

	m.manufacturer = manufacturer
	return nil
}

func (m *Medicine) SetManufactureDate(date string) error {
	fecha, err := time.Parse("02/01/2006", date)

	if err != nil {
		return fmt.Errorf("fecha inválida, use DD/MM/AAAA")
	}

	if fecha.After(time.Now()) {
		return fmt.Errorf("la fecha no puede ser futura")
	}

	m.manufactureDate = date
	return nil
}

func (m *Medicine) SetShelfLife(months int) error {
	if months <= 0 {
		return fmt.Errorf("la vida útil debe ser mayor a 0")
	}

	m.shelfLife = months
	return nil
}

func NewMedicine(name, manufacturer, date string, life int) (Medicine, error) {
	m := Medicine{}

	if err := m.SetName(name); err != nil {
		return Medicine{}, err
	}

	if err := m.SetManufacturer(manufacturer); err != nil {
		return Medicine{}, err
	}

	if err := m.SetManufactureDate(date); err != nil {
		return Medicine{}, err
	}

	if err := m.SetShelfLife(life); err != nil {
		return Medicine{}, err
	}

	return m, nil
}

func (m Medicine) ExpirationDate() string {
	fecha, _ := time.Parse("02/01/2006", m.manufactureDate)

	caducidad := fecha.AddDate(0, m.shelfLife, 0)

	return caducidad.Format("02/01/2006")
}

type Tablet struct {
	Medicine
	dosePerTablet  float64
	isPrescription bool
}
