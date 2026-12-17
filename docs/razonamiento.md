# Razonamientos del Objetivo 4
Describe los razonamientos detrás de las decisiones técnicas del proyecto respecto a los tests.

Se establece como criterio principal la puntuación global de cada repositorio dada por [OpenSSF Scorecard](https://openssf.org/projects/scorecard/) como una métrica de riesgo de la cadena de suministro del repositorio y de la higiene del proceso de desarrollo.

Como segundo criterio usaré la velocidad de compilación, carga y ejecución de los tests, ya que es relevante para la agilidad de desarrollo del proyecto. A falta de desarrollo de la lógica de negocio, de momento se usa un test trivial (2+2=4), una vez se desarrolle la lógica de negocio se traerán aquí los resultados y se re-comparará.

# Biblioteca de Aserciones
Las bibliotecas comparadas han sido: testify, gomega, gotest.tools, test e is. Por puntuación de OpenSSF gana testify con un 5.6 seguida de gomega con un 4.5. Aunque la diferencia es notable, se ejecutan tests de velocidad para compararlas 
Para la medición de velocidad se han ejecutado los tests triviales sin la biblioteca estándar (para testing) y godog sin compilar 10 veces y se ha sacado la media de cada uno. Se ha hecho lo mismo pero con ambos ya compilados. Testify puntúa 8.65s con compilación y 357ms sin compilación, mientras que gomega tarda un poco más con 9.49s y 386ms respectivamente. Combinando eso con la puntuación de OpenSSF, testing es el ganador indiscutible.
Go-cmp se ha excluido de la comparación porque es una herramienta de comparación, que aunque pone fácil crear aserciones tras las comparaciones, no lo hace por sí sola.

# Framework de Tests
Se han comparado testing (librería estándar de Go), Godog, Ginkgo, Gocheck y GoConvey a través de la API pública de OpenSSF Scorecard.
Con este criterio los dos candidatos más prometedores son testing y Godog, ambos empatados con un 6.2. Las demás herramientas han sido descartadas por puntuar menos.
Al comparar tiempos la diferencia es clara testing con compilación son 4,97 s, godog 6,85 s. Lo que importa, que es el día a día, sin compilación testing son 216 ms y godog 343 ms. Con lo que testing queda como ganador indiscutible dados mis criterios.

# Herramienta CLI para Ejecutar los Tests
Las herramientas comparadas han sido: go test y Maelstrom. Go test tiene una puntuación de 6.2 y Maelstrom de 2.8. En términos de velocidad no hay diferencia cuando hay que compilar (Malestrom 5.52s vs go test 5.28s) pero sí la hay cuando ya está todo compilado (que es el día a día) con Malestrom 168ms vs go test 236ms con una diferencia de casi 80ms por ejecución. Con una puntuación de menos de la mitad que go test se podría esperar que maelstrom fuera al menos el doble de rápido para compensar con la velocidad el primer criterio y seguir siendo considerada. Como no es así, pues tarda un 29% menos que go test, pesa más la puntuación y se decide go test como herramienta CLI.

Se han excluido de la comparación Please, Bazel, Pants y Buck2 porque son herramientas de gestión de tareas, y ya tenemos make. También se han excluido gotestsum, gotest, richgo, tparse y testx pues son interfaces que usan go test por debajo.