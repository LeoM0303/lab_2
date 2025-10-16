package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"os"
	"sort"
	"strings"
)

type SKLAD struct {
	Name     string
	Type     string
	Quantity int
	Cost     float64
}

func (s SKLAD) String() string {
	return fmt.Sprintf("Name: %-10s | Одиниця: %-8s | Count: %-4d | Price: %.2f", s.Name, s.Type, s.Quantity, s.Cost)
}

type SHOP struct {
	Items []SKLAD
}

func (sh *SHOP) AddItem(item SKLAD) {
	sh.Items = append(sh.Items, item)
}

func (sh *SHOP) SortByNameDesc() {
	sort.Slice(sh.Items, func(i, j int) bool {
		return sh.Items[i].Name > sh.Items[j].Name
	})
}

func (sh SHOP) FindByName(name string) *SKLAD {
	for _, item := range sh.Items {
		if strings.EqualFold(item.Name, name) {
			return &item
		}
	}
	return nil
}

func (sh SHOP) SaveToTextFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, item := range sh.Items {
		fmt.Fprintf(writer, "%s %s %d %.2f\n", item.Name, item.Type, item.Quantity, item.Cost)
	}
	return writer.Flush()
}

func (sh *SHOP) LoadFromTextFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var name, unit string
	var q int
	var c float64

	for {
		_, err := fmt.Fscanf(file, "%s %s %d %f\n", &name, &unit, &q, &c)
		if err != nil {
			break
		}
		sh.AddItem(SKLAD{Name: name, Type: unit, Quantity: q, Cost: c})
	}
	return nil
}

func (sh SHOP) SaveToBinaryFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := gob.NewEncoder(file)
	return encoder.Encode(sh.Items)
}

func (sh *SHOP) LoadFromBinaryFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := gob.NewDecoder(file)
	return decoder.Decode(&sh.Items)
}

func main() {
	shop := SHOP{}

	if err := shop.LoadFromTextFile("input.txt"); err != nil {
		fmt.Println("Eror", err)
		return
	}

	shop.SortByNameDesc()

	shop.SaveToTextFile("sorted.txt")

	shop.SaveToBinaryFile("shop.bin")

	var newShop SHOP
	newShop.LoadFromBinaryFile("shop.bin")

	fmt.Println("Products:")
	for _, item := range newShop.Items {
		fmt.Println(item)
	}

	fmt.Print("\nInput name of product for searching: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	searchName := scanner.Text()

	found := newShop.FindByName(searchName)
	if found != nil {
		fmt.Printf("Product find: %s | Count: %d | Price: %.2f\n",
			found.Name, found.Quantity, found.Cost)
	} else {
		fmt.Println("Product not found")
	}
}
