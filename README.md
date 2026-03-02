# FileOps / WebOps / ProcOps — Projet Go M1 DevOps

## Procédure d'exécution

### Prérequis
- Go 1.21+
- Connexion internet (pour la fonctionnalité Wikipedia)

### Installation des dépendances

```bash
go mod init projet_go
go get github.com/PuerkitoBio/goquery
```

### Lancer le programme

```bash
go run main.go
```

---

## Fonctionnalités implémentées

### Niveau visé : **12/20**

### Choix A — Analyse d'un fichier
- Taille du fichier en octets
- Nombre de lignes
- Nombre de mots

### Choix B — Analyse multi-fichiers
- Liste tous les fichiers `.txt` du dossier `data/`
- Génère un rapport dans `out/report.txt`

### Choix C — Wikipedia
- Télécharge une page Wikipédia (ex: `Go_(langage)`)
- Extrait le texte des paragraphes via `goquery`
- Sauvegarde dans `out/wiki_<article>.txt`

### Choix D — Processus
- Lister les processus actifs (Windows & macOS/Linux)
- Tuer un processus par PID avec confirmation

---

## Structure du projet

```
.
├── main.go
├── config.txt
├── go.mod
├── go.sum
├── data/
│   ├── input.txt
│   └── sample2.txt
├── out/
│   └── (fichiers générés ici)
└── README.md
```

---

## Comment faire fonctionner les scripts

### A — Analyse fichier
1. Choisir `A` dans le menu
2. Entrer le chemin d'un fichier texte, par exemple : `data/input.txt`
3. Le programme affiche la taille en octets, le nombre de lignes et le nombre de mots

### B — Multi-fichiers
1. Vérifier que le dossier `data/` contient des fichiers `.txt`
2. Choisir `B` dans le menu
3. Le rapport est généré automatiquement dans `out/report.txt`

### C — Wikipedia
1. Choisir `C` dans le menu
2. Entrer le nom exact d'un article Wikipedia (sans espaces), par exemple : `Golang` ou `Go_(langage)`
3. Le texte extrait est sauvegardé dans `out/wiki_<article>.txt`
> ⚠️ Une connexion Internet est requise

### D — Processus
1. Choisir `D` dans le menu
2. Entrer `1` pour lister les processus actifs
3. Entrer `2` pour tuer un processus : saisir le PID affiché dans la liste, puis confirmer avec `yes`
> ⚠️ Tuer certains processus système peut déstabiliser la machine, à utiliser avec précaution
