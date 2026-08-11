# Avisor

Avisor (si con S porque esta en english). Es una api para relevar datasets del gobierno de la ciudad (GCBA) y disponibilizarlos de una manera clara.
Es una API REST porque? porque pinto y es mas facil de consumir que los csvs que tiran en el portal de data. Ademas el formato API me permite agregar filtros especializados segun el dato. Por ejemplo si el dataset tiene cordenadas, puedo filtrar por GEO.

## Implementación

Va a estar hecho en GO, porque quiero practicar GO :) 

Mas adelante actualizo con la informacion necesaria.


## Datos

### public-works

El primer recurso disponible sera obras publicas (public-works)

con esta estructura de response: 

```json
{
    "name" : string,
    "jurisdiction" : string,
    "start_date": Date,
    "end_date": Date|null,
    "location": {
        "street": string|null,
        "street_number": string|null,
        "lat": string|null,
        "log": string|null,
    }

}
```