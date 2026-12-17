# Taller 3: Tienda con Agregar y Buscar

## Descripción

En este taller desarrollé un programa en Go para registrar productos de la Papelería Sol, utilizando estructuras, métodos, slices y punteros.

## Preguntas

### 1. De UML a Go

En Go agregué un puntero `*Producto` para poder acceder al producto original y un `error` para indicar cuando no se encuentra el producto solicitado.

### 2. Puntero al elemento

El stock cambió a 10 porque Buscar devuelve la dirección del producto original dentro del slice. Si utilizara `for _, p := range` y devolviera `&p`, modificaría una copia y el stock original seguiría en 15.

### 3. Valor o puntero

Agregar utiliza un receptor por puntero `*Tienda` porque necesita modificar el slice de productos de la tienda original y guardar los nuevos productos.