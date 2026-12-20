notas de rendimiento (bruteforce)

Mi PC: Ryzen 7 3700X, 8 núcleos / 16 hilos.
k=10, dim 128.
Comando: `go test -run '^$' -bench=BruteForceSearch -benchmem ./internal/index`

1) el sort (10.000 vectores)

| qué probé | ms/op | allocs/op |
|---|---|---|
| sort.Slice (reflexión) | ~1,96 | 24 |
| slices.SortFunc (genérico) | ~1,42 | 20 |
| sin sort (con `if false`) | ~0,28 | |

2) sort global vs top-k con heap por worker

| n | sort global | top-k | memoria top-k |
|---|---|---|---|
| 1.000 | ~0,138 ms | ~0,08 ms | |
| 10.000 | ~1,43 ms | ~0,27 ms | |
| 100.000 | ~16,7 ms | ~2,2 ms | 26 KB (antes 2,4 MB) |

3) goroutines: 1 worker vs 16 workers (con top-k, medido con `workers := 1`)

| n | 1 worker | 16 workers | speedup |
|---|---|---|---|
| 1.000 | 0,116 ms | ~0,078 ms | ~1,5x |
| 10.000 | 1,15 ms | ~0,28 ms | ~4x |
| 100.000 | 12,4 ms | ~2,2 ms | ~5,5x |

lo que aprendí:
- el sort global se llevaba ~1,15 ms de los 1,42 ms (10k). Lo lento era ordenar, no calcular cosenos.
- pprof (go tool pprof) mostraba sort.Slice y reflectlite.Swapper como lo más pesado. Cambiar a slices.SortFunc quitó la reflexión y bajó de 1,96 a 1,42.
- el top-k con container/heap por worker evita ordenar todo y no necesita un arreglo de tamaño n.
- las goroutines sí ganan (hasta ~5,5x con 100k), pero lo vi mal al principio: `-cpu 1` no limitó el paralelismo en mis mediciones (no sé por qué), así que no sirve como línea base. La base real es el código con 1 worker.
- los 4,12 ms de la Mac (8 hilos, código secuencial) no se pueden comparar con estos.

pendiente:
- que el número de workers sea un parámetro y medir 1, 2, 4, 8 y 16 workers (curva de escalado)
- context.Context para cancelar búsquedas