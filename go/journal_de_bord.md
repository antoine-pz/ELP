# Journal de Bord

*PS (pour M.Frenot) : Je sais qu'en principe il ne faut pas faire de journal de bord parce que l'historique des commits sur github sert déjà à ça...
Mais bon c'est quand même pratique pour directement savoir où on s'est arrêté et ce qu'on projette de faire ensuite*

## 22 décembre 2026

- Création d'un dossier experiments-go pour tester le langage et la librairie qui va être utilisée

- Création de go.mod, go.sum, main.go pour tester corentings/chess/v2 et les fonctions disponibles (Game, Position, Board, Move, Square, NewGame)

- Création de minimax.go pour implémenter l'algo MiniMax en séquentielle, j'ai repris exactement la forme de l'algo selon Bruce Moreland

---

# Pour la suite

- Faire des appels à minimax.go dans main.go pour tester que ça fonctionne bien

- Il faudra probablement switcher de MiniMax vers NegaMax pour alléger le code et gagner en temps (le gain sera probablment très négligeable mais ça s'inscrit dans la logique du projet et ça pourra être mesuré)

- Implémenter la version Parallèle (avec des workers) de l'algo