package main

import "fmt"

func insertionSort(a []int) {
    for i := 1; i < len(a); i++ {
        temp, j := a[i], i-1
        for ; j >= 0 && a[j] > temp; j-- {
            a[j+1] = a[j]
        }
        a[j+1] = temp
    }
}

func main() {
    var data []int
    var x int
    for _, err := fmt.Scan(&x); err == nil && x >= 0; _, err = fmt.Scan(&x) {
        data = append(data, x)
    }

    insertionSort(data)

    for i, v := range data {
        if i > 0 { fmt.Print(" ") }
        fmt.Print(v)
    }
    fmt.Println()

    tetap, jarak := false, 0
    if len(data) >= 2 {
        tetap = true
        jarak = data[1] - data[0]
        for i := 2; i < len(data); i++ {
            if data[i]-data[i-1] != jarak {
                tetap = false
                break
            }
        }
    }

    if tetap {
        fmt.Printf("Data berjarak %d\n", jarak)
    } else {
        fmt.Println("Data berjarak tidak tetap")
    }
}