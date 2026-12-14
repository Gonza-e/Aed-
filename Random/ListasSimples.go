// Carga ordenada

si prim = nil entonces 
	*q.prox:= prim 
	prim:= q 
sino 
	ant:= nil; p:= prim 
	Mientras p <> nil y (*q.dato < *p.dato) hacer 
		ant:= p 
		p:= *p.prox 
	FM 

	si p = prim entonces // o ant = nil 
		*q.prox:= prim  // o *q.prox:= p 
		prim:= q 
	sino 
		*ant.prox:= q
		*q.prox:= p 
	Fsi 
Fsi 

// Carga apilada 

*q.prox:= prim 
prim:= q 

// carga encolada (con puntero ult)

si prim = nil entonces 
	*q.prox:= prim 
	prim:= q 
	ult:= q 
sino 
	*q.prox:= *ult.prox // o nil 
	*ult.prox:= q 
	ult:= q 
Fsi 

// eliminar elementos de una lista

si p = prim entonces 
	prim:= *prim.prox 
sino 
	*ant.prox:= *p.prox
Fsi 