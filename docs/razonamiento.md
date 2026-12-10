# Razonamientos del Objetivo 4
Describe los razonamientos detrás de las decisiones técnicas del proyecto respecto a los tests.

Se establece como criterio principal la puntuación global de cada repositorio dada por [OpenSSF Scorecard](https://openssf.org/projects/scorecard/) como una métrica de riesgo de la cadena de suministro del repositorio y de la higiene del proceso de desarrollo.

# Framework de Tests
Se han comparado testing (librería estándar de Go), Godog, Ginkgo, Gocheck y GoConvey a través de la API pública de OpenSSF Scorecard.
Con este criterio los dos candidatos más prometedores son testing y Godog, ambos empatados con un 6.2. Las demás herramientas han sido descartadas por puntuar menos.

Como criterio de desempate usaré la velocidad de compilación, carga y ejecución de los tests, ya que es relevante para la agilidad de desarrollo del proyecto.

Para el desempate se ha creado un test trivial en cada herramienta que comprueba que 2 más 2 es igual a 4. Se han ejecutado sin la biblioteca estándar (para testing) y godog sin compilar 10 veces y se ha sacado la media de cada uno. Se ha hecho lo mismo pero con ambos ya compilados. En ambos casos la diferencia es clara, e incluso notable a la hora de trabajar. Testing con compilación son 4,97 s, godog 6,85 s. Lo que importa, que es el día a día, sin compilación testing son 216 ms y godog 343 ms. Con lo que testing queda como ganador indiscutible dados mis criterios.

# Biblioteca de Aserciones