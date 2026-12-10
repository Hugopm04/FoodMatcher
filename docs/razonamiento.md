# Razonamientos del Objetivo 4
Describe los razonamientos detrás de las decisiones técnicas del proyecto respecto a los tests.

Se establece como criterio principal la puntuación global de cada repositorio dada por [OpenSSF Scorecard](https://openssf.org/projects/scorecard/) como una métrica de riesgo de la cadena de suministro del repositorio y de la higiene del proceso de desarrollo.

# Framework de Tests
Se han comparado testing (librería estándar de go), Godog, Ginkgo, Gocheck y GoConvey a través de la API pública de OpenSSF Scorecard.
Con este criterio los dos candidatos más prometedores son testing y Godog, ambos empatados con un 6.2. Las demás herramientas han sido descartadas por puntuar menos.

 Como criterio de desempate usaré la velocidad de compilación, carga y ejecución de los tests, ya que es relevante para la agilidad de desarrollo del proyecto.

# Biblioteca de Aserciones