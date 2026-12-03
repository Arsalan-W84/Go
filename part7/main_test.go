package main

import (
	"math"
	"testing"
)


func TestPerimeter(t *testing.T) {

	checkPeri := func(t testing.TB , sh Shape, want float64) {
		t.Helper()
		got:= sh.Perimeter()
		if(math.Abs(got-want) > 0.01){
			t.Errorf("got:%g\n want:%g\n got!=want",got,want)
		}
	}

	// t.Run("Perimeter of rectangle" , func(t *testing.T) {
	// 	rect := Rectangle{5.0 , 6.0}
	// 	checkPeri(t,rect,22.0)
	// })

	// t.Run("Perimeter of circle" , func(t *testing.T) {
	// 	c := Circle{5.0}
	// 	checkPeri(t, c, 31.42)
	// })
	PeriTests := []struct{
		sh Shape
		want float64
	}{
		{sh: Rectangle{height: 12, width: 6},want:  36.0},
		{sh:Circle{radius: 10}, want: 62.83},
	}

	for _,tt := range PeriTests {
		checkPeri(t,tt.sh,tt.want)
	}
}

func TestArea(t *testing.T){
	checkArea := func(t testing.TB , sh Shape, want float64) {
		t.Helper()
		got := sh.Area()
		if(math.Abs(got - want) > 0.01) {
			t.Errorf("got:%g \n want:%g \n got!=want",got,want)
		}
	}

	AreaTests := []struct{
		sh Shape
		want float64
	}{
		{sh : Rectangle{height : 12, width: 6}, want : 72.0},
		{sh : Circle{radius: 10}, want: 314.1592653589793},
	}
	for _,tt := range AreaTests{
		checkArea(t, tt.sh, tt.want)
	}
}