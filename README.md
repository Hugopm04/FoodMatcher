# Servicio Móvil FoodMatcher

_Para el objetivo 1 referirse a [Planificación](#planificación)_

## Descripción del problema

Tomar la decisión de qué cocinar para luego comerlo si debe haber un consenso mutuo entre un grupo de personas familiares entre sí que se encuentran presencialmente juntos presenta dificultades debido a lo compleja que puede volverse dicha decisión.
Esta depende de factores muy limitantes, como los alimentos disponibles o las alergias e intolerancias pasando por factores más situacionales, como el tiempo de cocción o el esfuerzo necesario y, finalmente, los más subjetivos, como lo que le apetece comer a cada individuo. Todos ellos son determinantes para la comida final, pues si se requiere un consenso al 100%, basta con que a una persona no le apetezca X para que dicha comida sea descartada.
Tener en cuenta todos estos factores para llegar a una decisión común no es tarea fácil y más teniendo en cuenta que la complejidad aumenta de forma considerable conforme aumenta el número de personas.

## Condiciones de Éxito
El problema se da por resuelto si se encuentra una receta que satisfaga todas las restricciones del grupo. De no existir dicha receta, la solución al problema será aquella que satisfaga la mayor cantidad de restricciones fuertes por orden, y en caso de empate, la mayor cantidad de restricciones débiles por orden.

## Planificación
Perfiles de potenciales usuarios: [docs/personas.md](docs/personas.md)
User Journey: [docs/journey.md](docs/journey.md)
Historias de Usuario: [docs/historias_usuario.md](docs/historias_usuario.md)
Las Issues de las HU: https://github.com/Hugopm04/FoodMatcher/issues?q=label%3Auser-stories
Los milestones: https://github.com/Hugopm04/FoodMatcher/milestones
Glosario de términos: [docs/glosario.md](docs/glosario.md)

## Automatización de Tareas

El razonamiento seguido para elegir el gestor de dependencias y el fichero de tareas puede encontrarse en [razonamiento.md](docs/razonamiento.md)
Para iniciar el taskfile: make check



## Configuración del Repositorio
Puede ser encontrada en: [configuración](docs/configuracion.md)

## Tarjetas del Juego de Rol

### Tarjeta 0.2

Tarjeta de cliente actualizada. Entrevista real a una persona con el problema, incluyendo preguntas y respuestas.
[Tarjeta de validación del juego de rol 0.2](img/Juego%20de%20Rol%200.2.jpg)