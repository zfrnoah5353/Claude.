# Lumen — launcher de jeux léger

Un seul `.exe` (~12 Mo) qui regroupe tous les jeux du PC : **Steam, Epic Games, Riot (Valorant, LoL), Battle.net, Roblox, GOG, Ubisoft Connect, Minecraft**, plus n'importe quel `.exe` / raccourci ajouté à la main.

- **Accueil** : grande image du jeu, logo, temps de jeu, bouton Jouer, « Continuer à jouer ».
- **Bibliothèque** : jaquettes animées, filtres par launcher, favoris, recherche, tri.
- **Statistiques** : aujourd'hui / 7 j / 30 j / total, temps par jeu, récap du mois, habitudes par heure, stockage, dernières sessions. Le temps de jeu est mesuré automatiquement (même lancé depuis Steam/Epic) et le temps Steam est importé.
- **Captures** : captures Windows, Xbox Game Bar, Steam et NVIDIA au même endroit.
- **Mode performance** : coupe flou/animations, et pendant une partie réduit Lumen, libère sa RAM, baisse sa priorité, peut activer le plan d'alimentation « Performances élevées » et donner la priorité CPU au jeu.
- **Moniteur système** : CPU, RAM, GPU et températures en direct (cartes NVIDIA lues directement), disques, réseau ; liste des programmes qui prennent de la RAM avec ceux qui sont inutiles mis en avant et fermables en un clic (« Tout fermer ») ; gestion des programmes au démarrage de Windows ; nettoyage (fichiers temporaires, corbeille, rapports de plantage, cache des shaders).
- **Apparence / Système** : couleur d'accent, taille des jaquettes, démarrage avec Windows, clé SteamGridDB optionnelle pour les jaquettes hors Steam.

## Utilisation

Télécharger `release/Lumen.exe` et le lancer (Windows 10/11, WebView2 déjà inclus dans Windows).
Au premier lancement, Windows SmartScreen peut afficher « Windows a protégé votre ordinateur » : *Informations complémentaires → Exécuter quand même* (l'exe n'est pas signé).

Données : `%APPDATA%\Lumen` · cache des images : `%LOCALAPPDATA%\Lumen`.

## Compiler

```
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.1
cd lumen
wails build -platform windows/amd64 -trimpath -ldflags "-s -w" -s -skipbindings
```

Go + Wails v2 (WebView2), interface en HTML/CSS/JS sans framework dans `frontend/dist`.
