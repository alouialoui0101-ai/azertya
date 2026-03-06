Algorithme SommeElementsDistincts

Variables
    ensemble1, ensemble2 : ARRAY[ ] of INTEGER
    somme, i, j : INTEGER
    present : BOOLEAN

Début

// Exemple de données
ensemble1 := [3, 1, 7, 9]
ensemble2 := [2, 4, 1, 9, 3]

somme := 0

// Ajouter les éléments distincts de ensemble1
Pour i de 0 à longueur(ensemble1)-1 Faire
    present := FAUX
    Pour j de 0 à longueur(ensemble2)-1 Faire
        Si ensemble1[i] = ensemble2[j] Alors
            present := VRAI
            Sortir // element présent dans les deux ensembles
        FinSi
    FinPour
    Si present = FAUX Alors
        somme := somme + ensemble1[i]
    FinSi
FinPour

// Ajouter les éléments distincts de ensemble2
Pour i de 0 à longueur(ensemble2)-1 Faire
    present := FAUX
    Pour j de 0 à longueur(ensemble1)-1 Faire
        Si ensemble2[i] = ensemble1[j] Alors
            present := VRAI
            Sortir
        FinSi
    FinPour
    Si present = FAUX Alors
        somme := somme + ensemble2[i]
    FinSi
FinPour

Ecrire("Somme des éléments distincts :", somme)

Fin