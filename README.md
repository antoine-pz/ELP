# Projet ELP

Groupe 10
Antoine, Tim et Omar

---

# Etapes

## 1) Bibliothèque d'échecs

Il faut absolument trouver une bibliothèque Go simple qui gère les coups légaux et l'application des coups aux échecs parce que cette partie n'est pas du tout le but du projet et doit être déléguée.

## 2) Algorithme Minimax

Il faut faire une première version `func minimaxSeq(board, depth)` qui implémente l'algo Minimax. Une fonction d'évaluation simple (valeur des pièces + potentiellement des PST (Piece Square Tables) pour des bonus positionnels) suffira au début.

## 3) Goroutine

Il faut se renseigner sur les goroutines et tester la parallélisation d'abord au niveau de la racine et éviter de descendre trop bas au début (fixer la depth).

## 4) Comparaisons

Comparer les temps d'exécutions entre `minimaxSeq` et la version parallèle sur des positions données en faisant varier la profondeur.