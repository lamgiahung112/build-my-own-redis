package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"time"

	"github.com/lamgiahung112/build-my-own-redis/client"
	"github.com/lamgiahung112/build-my-own-redis/lib"
	"github.com/lamgiahung112/build-my-own-redis/server"
)

const port = 8181

func main() {
	srv := &server.Server{}
	if err := srv.Start(port); err != nil {
		log.Fatal(err)
	}
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go srv.Serve(ctx)

	time.Sleep(100 * time.Millisecond)

	c := client.NewClient("localhost", port)
	if err := c.Connect(); err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	simpleStringExample(c)
	bulkStringExample(c)
	integerExample(c)
	booleanExample(c)
	doubleExample(c)
	bigNumberExample(c)
	nullExample(c)
	expirationExample(c)
	deleteExample(c)
}

func simpleStringExample(c *client.Client) {
	fmt.Println("=== Simple String ===")

	err := c.Set([]byte("greeting"), lib.NewSimpleStringValue("Hello, Redis!"))
	if err != nil {
		log.Fatal(err)
	}

	val, err := c.Get([]byte("greeting"))
	if err != nil {
		log.Fatal(err)
	}

	str, _ := val.String()
	fmt.Printf("greeting = %s\n\n", str)
}

func bulkStringExample(c *client.Client) {
	fmt.Println("=== Bulk String ===")

	data := []byte("Binary data: \x00\x01\x02\xff")
	err := c.Set([]byte("binary"), lib.NewBulkStringValue(data))
	if err != nil {
		log.Fatal(err)
	}

	val, err := c.Get([]byte("binary"))
	if err != nil {
		log.Fatal(err)
	}

	str, _ := val.String()
	fmt.Printf("binary = %q\n\n", str)
}

func integerExample(c *client.Client) {
	fmt.Println("=== Integer ===")

	err := c.Set([]byte("counter"), lib.NewIntegerValue(42))
	if err != nil {
		log.Fatal(err)
	}

	val, err := c.Get([]byte("counter"))
	if err != nil {
		log.Fatal(err)
	}

	num, _ := val.Int64()
	fmt.Printf("counter = %d\n", num)

	err = c.Set([]byte("negative"), lib.NewIntegerValue(-100))
	if err != nil {
		log.Fatal(err)
	}

	val, err = c.Get([]byte("negative"))
	if err != nil {
		log.Fatal(err)
	}

	num, _ = val.Int64()
	fmt.Printf("negative = %d\n\n", num)
}

func booleanExample(c *client.Client) {
	fmt.Println("=== Boolean ===")

	err := c.Set([]byte("active"), lib.NewBooleanValue(true))
	if err != nil {
		log.Fatal(err)
	}

	val, err := c.Get([]byte("active"))
	if err != nil {
		log.Fatal(err)
	}

	b, _ := val.Bool()
	fmt.Printf("active = %v\n", b)

	err = c.Set([]byte("deleted"), lib.NewBooleanValue(false))
	if err != nil {
		log.Fatal(err)
	}

	val, err = c.Get([]byte("deleted"))
	if err != nil {
		log.Fatal(err)
	}

	b, _ = val.Bool()
	fmt.Printf("deleted = %v\n\n", b)
}

func doubleExample(c *client.Client) {
	fmt.Println("=== Double ===")

	err := c.Set([]byte("pi"), lib.NewDoubleValue(3.14159265359))
	if err != nil {
		log.Fatal(err)
	}

	val, err := c.Get([]byte("pi"))
	if err != nil {
		log.Fatal(err)
	}

	f, _ := val.Float64()
	fmt.Printf("pi = %v\n", f)

	err = c.Set([]byte("infinity"), lib.NewDoubleValue(math.Inf(1)))
	if err != nil {
		log.Fatal(err)
	}

	val, err = c.Get([]byte("infinity"))
	if err != nil {
		log.Fatal(err)
	}

	f, _ = val.Float64()
	fmt.Printf("infinity = %v\n", f)

	err = c.Set([]byte("neg_infinity"), lib.NewDoubleValue(math.Inf(-1)))
	if err != nil {
		log.Fatal(err)
	}

	val, err = c.Get([]byte("neg_infinity"))
	if err != nil {
		log.Fatal(err)
	}

	f, _ = val.Float64()
	fmt.Printf("neg_infinity = %v\n\n", f)
}

func bigNumberExample(c *client.Client) {
	fmt.Println("=== Big Number ===")

	bigNum := new(big.Int)
	bigNum.SetString("123456789012345678901234567890", 10)

	err := c.Set([]byte("huge"), lib.NewBigIntValue(bigNum))
	if err != nil {
		log.Fatal(err)
	}

	val, err := c.Get([]byte("huge"))
	if err != nil {
		log.Fatal(err)
	}

	n, _ := val.BigInt()
	fmt.Printf("huge = %s\n\n", n.String())
}

func nullExample(c *client.Client) {
	fmt.Println("=== Null ===")

	val, err := c.Get([]byte("nonexistent_key"))
	if err != nil {
		log.Fatal(err)
	}

	if val == nil {
		fmt.Println("nonexistent_key = (nil)")
	}
	fmt.Println()
}

func expirationExample(c *client.Client) {
	fmt.Println("=== Expiration ===")

	err := c.SetWithExp([]byte("temp"), 2, lib.NewSimpleStringValue("I will expire"))
	if err != nil {
		log.Fatal(err)
	}

	val, err := c.Get([]byte("temp"))
	if err != nil {
		log.Fatal(err)
	}

	str, _ := val.String()
	fmt.Printf("temp (before expiry) = %s\n", str)

	fmt.Println("Waiting 3 seconds...")
	time.Sleep(3 * time.Second)

	val, err = c.Get([]byte("temp"))
	if err != nil {
		log.Fatal(err)
	}

	if val == nil {
		fmt.Println("temp (after expiry) = (nil)")
	}
	fmt.Println()
}

func deleteExample(c *client.Client) {
	fmt.Println("=== Delete ===")

	err := c.Set([]byte("to_delete"), lib.NewSimpleStringValue("delete me"))
	if err != nil {
		log.Fatal(err)
	}

	count, err := c.Del([]byte("to_delete"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Deleted %d key(s)\n", count)

	count, err = c.Del([]byte("nonexistent"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Deleted %d key(s) (nonexistent)\n", count)
}

