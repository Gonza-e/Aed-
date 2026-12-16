Accion modelo1 es 
	Ambiente 
		nodoP = registro 
			pass: puntero a nodo 
			cat: AN(10)
			prox: puntero a nodoP
		Freg
		primP,pP,qP,antP: puntero a nodoP 

		nodo = registro 
			car: AN(1)
			prox: puntero a nodo 
		Freg 
		prim,p,q,ant: puntero a nodo 

		sec: secuencia de caracteres 
		v,p: caracter 
		categoria: AN
		correctas,fallidas,num,mayor: entero
		A: arreglo[1...4] de entero 
		Digitos = ("1","2","3","4","5","6","7","8","9")

		Procedimiento cargarListaSec()
			Nuevo(q); *q.car:= v 

			*q.prox:= prim 
			prim:= q 
		FP 

		Procedimiento eliminarListaSec(primero:puntero a nodo)
			p:= primero 
			Mientras p <> nil hacer 
				primero:= *primero.prox 
				disponer(p)
				p:= primero 
			FM 
		FP 

		Funcion caracterRepetido(p:puntero a nodo): booleano 
			si *p.prox = nil entonces 	
				caracterRepetido:= falso 
			sino 
				si *p.car = *(p.prox).car entonces 
					caracterRepetido:= verdadero 
				sino 
					caracterRepetido:= caracterRepetido(*p.prox)
				Fsi 
			Fsi 
		FP 

		Funcion long(p:puntero a nodo): entero
			si p = nil entonces 
				long:= 0 
			sino 
				long:= 1+long(*p.prox)
			Fsi 
		FF 

		Procedimiento analizar()
			Ambiente
				longitud,especial,digito,letra: entero
			Proceso 
				longitud:= 0; especial:= 0; digito:= 0; letra:= 0
				
				longitud:= long(prim)

				p:= prim
				Mientras p <> nil hacer 
					si (*p.car >= "A" y *p.car <= "Z") o (*p.car >= "a" y *p.car <= "z") entonces 
						letra:= letra+1 
					sino 
						si *p.car en Digitos entonces
							digito:= digito+1
						sino 
							especial:= especial+1
						Fsi 
					Fsi 
					p:= *p.prox
				FM 

				si longitud < 6 y (letra >= 1 y digito >= 1) entonces 
					categoria:= "Basico"
				sino 	
					si (longitud => 6 y longitud <= 8) y (letra >= 1 y (digito >= 1 y especial = 1)) entonces 
						categoria:= "Estandar"
					sino 
						si (longitud => 9 y longitud <= 12) y (letra >= 1 y (digito >= 1 y especial >= 1)) entonces 
							categoria:= "Avanzado"
						sino 
							si (longitud >= 12) y (letra >= 1 y (digito >= 1 y especial >= 1)) entonces 
								categoria:= "Premium"
							sino 	
								eliminarListaSec(prim)
								fallidas:= fallidas+1
							Fsi 
						Fsi 
					Fsi 
				Fsi 
			FProceso 
		FP 

		Funcion esMayor(actual,nuevo:puntero a nodo): booleano 
			si nuevo = nil entonces 
				esMayor:= falso 
			sino 
				si actual = nil entonces 
					esMayor:= verdadero 
				sino 
					si *nuevo.car > *actual.car entonces 
						esMayor:= verdadero
					sino 
						si *nuevo.car < *actual.car entonces 
							esMayor:= falso 
						sino 
							esMayor:= esMayor(*actual.prox,*nuevo.prox)
						Fsi 
					Fsi 
				Fsi 
			Fsi 
		FF 

		Procedimiento cargaOrdenada()
			si primP = nil entonces 
				*qP.prox:= primP 
				primP:= qP 
			sino 
				antP:= nil; pP:= primP
				Mientras p <> nil y esMayor(pP,qP) hacer 
					antP:= pP 
					*pP.prox:= antP 
				FM 

				si pP = primP entonces 
					*qP.prox:= primP 
					primP:= qP
				sino 
					*antP.prox:= qP 
					*qP.prox:= pP 
				Fsi 
			Fsi 
		FP 

		Procedimiento crearNodo()
			Nuevo(qP); *qP.cat:= categoria 
			*qP.pass:= prim 
			prim:= nil 

			segun categoria hacer 
				"Basico": num:= 1
				"Estandar": num:= 2 
				"Avanzado": num:= 3
				"Premium": num:= 4
			Fsegun 

			A[num]:= A[num]+1		
		FP 

		Funcion mostrarCat(n:entero): AN 
			segun n hacer 
				1: mostrarCat:= "Basico"
				2: mostrarCat:= "Estandar"
				3: mostrarCat:= "Avanzado"
				4: mostrarCat:= "Premium"
			Fsegun 
		FF

	Proceso 
		ARR(sec); AVZ(sec,v)
		categoria:= ""; correctas:= 0; fallidas:= 0; num:= 0; mayor:= 0
		prim:= nil; primP:= nil 

		Para i:= 1 hasta 4 hacer 
			A[i]:= 0 
		FPara 

		Mientras NFDS(sec) hacer 
			Mientras v <> "*" hacer 
				cargarListaSec()
				AVZ(sec,v)
			FM 
			AVZ(sec,v)

			si caracterRepetido(prim) entonces 
				fallidas:= fallidas+1
				eliminarListaSec(prim)
			sino 
				analizar()
				crearNodo()
				cargaOrdenada()
			Fsi 
		FM 
		Cerrar(sec)

		// Consigna d
		Esc("Porcentaje de descartados:",(fallidas/(fallidas+correctas))*100,"%")

		// Consigna b 
		Para i:= 1 hasta 4 hacer 
			Esc("Categoria: ",mostrarCat(i)," Cantidad: ",A[i])

			si A[i] > mayor entonces 
				num:= i 
				mayor:= A[i]
			Fsi 
		FPara 

		// Consigna c
		Para i:= 1 hasta 4 hacer 
			si mayor = A[i] entonces 
				Esc("Categoria con mayor cantidad de codigos almacenados:",mostrarCat(i))
			Fsi 
		FPara 
	FProceso 
FAccion 
		


