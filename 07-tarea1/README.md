# Taller 1: Structs en Go

## Descripción

En este taller desarrollé un programa en Go para registrar información de los libros de una librería.

Utilicé dos estructuras llamadas `Autor` y `Libro`. Cada libro contiene un título, número de páginas, precio y los datos de su autor.

También realicé pruebas para comprender la diferencia entre modificar una estructura mediante copia y mediante puntero.

## Cómo ejecutar

Para ejecutar el programa, se utiliza el comando:

`go run .`

El programa muestra siete líneas:

1. Los datos del primer libro, incluido su autor vacío.
2. Los datos del segundo libro.
3. El nuevo precio del primer libro.
4. El precio después de aplicar un descuento mediante copia.
5. El precio después de aplicar un descuento mediante puntero.
6. El título y autor del primer libro.
7. El título y autor del segundo libro.

## Pruebas realizadas

Al ejecutar el programa, obtuve los siguientes resultados esperados:

- Primer libro: Cuentos de la luna, 180 páginas y precio 12.5.
- Segundo libro: Atlas del mar, 320 páginas y precio 25.
- Precio modificado del primer libro: 10.
- Descuento mediante copia: 25.
- Descuento mediante puntero: 20.
- Autor del primer libro: Ana Mora (Chile).
- Autor del segundo libro: Rosa Vega (Peru).

También realicé la prueba de quitar el símbolo `&` para comprobar el error de tipos.

## Preguntas

### a) ¿Por qué el precio sigue en 25 con copia y baja a 20 con puntero?

Cuando utilicé `aplicarDescuentoCopia(l2, 20)`, la función recibió una copia del libro. Por eso, aunque se calculó el descuento, el precio original continuó siendo 25.

En cambio, cuando utilicé `aplicarDescuento(&l2, 20)`, la función recibió un puntero al libro original. Esto permitió modificar directamente su precio y reducirlo de 25 a 20.

### b) ¿Qué sucede al quitar el símbolo &?

Al quitar el símbolo `&`, Go muestra un error de tipos porque la función `aplicarDescuento` necesita recibir un puntero de tipo `*Libro`, pero se le está enviando un valor de tipo `Libro`.

Esto me permitió comprender que el símbolo `&` sirve para obtener la dirección de memoria de una variable y pasarla a una función que espera un puntero.