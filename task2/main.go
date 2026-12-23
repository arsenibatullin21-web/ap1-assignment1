package main

import (
	"fmt"
	"sort"
	"strings"
)

type Inventory map[string]map[string]int

func validateQuantity(n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	return nil
}

func Add(inv Inventory, branch, isbn string, n int) error {
	if err := validateQuantity(n); err != nil {
		return err
	}
	if inv[branch] == nil {
		inv[branch] = make(map[string]int)
	}
	inv[branch][isbn] += n
	return nil
}

func Remove(inv Inventory, branch, isbn string, n int) error {
	if err := validateQuantity(n); err != nil {
		return err
	}

	books, ok := inv[branch]
	if !ok {
		return fmt.Errorf("unknown branch %q", branch)
	}

	copies := books[isbn]
	if copies < n {
		return fmt.Errorf("branch %s has only %d copies of %s", branch, copies, isbn)
	}

	books[isbn] -= n
	if books[isbn] == 0 {
		delete(books, isbn)
	}
	if len(books) == 0 {
		delete(inv, branch)
	}
	return nil
}

func Transfer(inv Inventory, from, to, isbn string, n int) error {
	if from == to {
		return fmt.Errorf("cannot transfer within branch %s", from)
	}
	if err := Remove(inv, from, isbn, n); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	return Add(inv, to, isbn, n)
}

func Total(inv Inventory, isbn string) int {
	total := 0
	for _, books := range inv {
		total += books[isbn]
	}
	return total
}

func Report(inv Inventory) string {
	branches := make([]string, 0, len(inv))
	for branch := range inv {
		branches = append(branches, branch)
	}
	sort.Strings(branches)

	lines := make([]string, 0, len(branches))
	for _, branch := range branches {
		books := inv[branch]
		isbns := make([]string, 0, len(books))
		for isbn := range books {
			isbns = append(isbns, isbn)
		}
		sort.Strings(isbns)

		parts := make([]string, 0, len(isbns))
		for _, isbn := range isbns {
			parts = append(parts, fmt.Sprintf("%s=%d", isbn, books[isbn]))
		}
		lines = append(lines, fmt.Sprintf("%s: %s", branch, strings.Join(parts, ", ")))
	}
	return strings.Join(lines, "\n")
}

func main() {
	const isbnPhysics = "0306406152"
	const isbnAlgorithms = "123456789X"

	inv := make(Inventory)
	_ = Add(inv, "Astana", isbnPhysics, 5)
	_ = Add(inv, "Astana", isbnAlgorithms, 2)
	_ = Add(inv, "Almaty", isbnPhysics, 1)
	_ = Add(inv, "Shymkent", isbnAlgorithms, 1)

	fmt.Println(Report(inv))
	fmt.Println("total 0306406152:", Total(inv, isbnPhysics))

	_ = Transfer(inv, "Astana", "Almaty", isbnPhysics, 2)
	_ = Remove(inv, "Almaty", isbnPhysics, 3)
	_ = Remove(inv, "Shymkent", isbnAlgorithms, 1)

	if err := Remove(inv, "Aktobe", isbnAlgorithms, 1); err != nil {
		fmt.Println("error:", err)
	}
	if err := Add(inv, "Astana", isbnAlgorithms, -2); err != nil {
		fmt.Println("error:", err)
	}
	if err := Transfer(inv, "Astana", "Almaty", isbnAlgorithms, 5); err != nil {
		fmt.Println("error:", err)
	}
	if err := Transfer(inv, "Astana", "Astana", isbnAlgorithms, 1); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("--- after changes ---")
	fmt.Println(Report(inv))
	fmt.Printf("branches: %d | total 0306406152: %d\n", len(inv), Total(inv, isbnPhysics))
}
