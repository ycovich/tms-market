package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

func main() {
	if err := run(os.Stdout); err != nil {
		slog.Error("print checkout receipts", "err", err)
		os.Exit(1)
	}
}

func run(out io.Writer) error {
	bags := int64(3)
	const bagPrice = 3_000
	subtotal := bags * bagPrice

	if _, err := fmt.Fprintf(out, "Кофе, %d уп. · без скидки %d.%02d руб.\n",
		bags, subtotal/100, subtotal%100); err != nil {
		return err
	}
	if err := printReceipt(out, "10%", subtotal, tenPercentOff); err != nil {
		return err
	}
	return printReceipt(out, "15 руб. от 100 руб.", subtotal, fifteenOffFromHundred)
}

func printReceipt(
	out io.Writer,
	coupon string,
	subtotal int64,
	discount func(int64) int64,
) error {

	total := subtotal - discount(subtotal)
	_, err := fmt.Fprintf(out, "%s · к оплате %d.%02d руб.\n", coupon, total/100, total%100)
	return err
}

func tenPercentOff(subtotal int64) int64 {
	return subtotal / 10
}

func fifteenOffFromHundred(subtotal int64) int64 {
	if subtotal < 10_000 {
		return 0
	}
	return 1_500
}
