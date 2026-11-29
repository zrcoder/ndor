## Square

Move forward then turn right 90 degrees, four times.

```c
penColor "lightgreen"
penWidth 3
for range 4 {
    step 10
    right 90
}
```

## Star

Move forward and turn right 144 degrees, five times; the turtle ends exactly back at the start.

```c
penColor "orange"
for range 5 {
    step 10
    right 144
}
```

## Backward

Pass a negative number to `step`; with the pen down it draws in reverse. Turn first to make the effect visible:

```c
step 8
right 90
step -8
```

## Colored squares

Change colors in a loop to draw three connected squares, each turned 30° from the previous one (a chain, not a ring around a point).

```c
func squar() {
    step 5
    right 90
    step 5
    right 90
    step 5
    right 90
    step 5
}

colors := ["red", "green", "blue"]

for c <- colors {
    penColor c
    squar
    right 30
}
```
