# Lumen 2 — launcher de jeux léger

Un seul `.exe` (~12 Mo) qui regroupe tous les jeux du PC : **Steam, Epic Games, Riot (Valorant, LoL), Battle.net, Roblox, GOG, Ubisoft Connect, Minecraft**, plus n'importe quel `.exe` / raccourci ajouté à la main.

### Nouveautés de la version 2
- **Nouveau look** : l'image du jeu remplit toute la fenêtre, panneaux en verre dépoli, dock de jeux récents en haut (avec effet loupe), rail des favoris à droite, bouton « JOUER » blanc.
- **Animations partout** : changements de page fondus et floutés, le fond d'écran glisse d'un jeu à l'autre, jaquettes en 3D qui suivent la souris avec un reflet, cascade à l'apparition des listes, chiffres qui défilent dans les stats, écran de lancement plein cadre.
- **Page jeu** : fais défiler sous l'image pour voir la fiche (description Steam en français, développeur, éditeur, date de sortie, temps total, 14 derniers jours, activité, dernières sessions) et **choisir le fond d'écran** parmi les captures officielles (ou une image à toi).
- **Applis & launchers** : Steam, Epic Games Launcher, Riot Client, Battle.net, EA app, Ubisoft Connect, GOG Galaxy, Rockstar, **CurseForge**, Modrinth, Prism, Discord, Medal, Overwolf/Outplayed, NVIDIA App, Spotify, OBS… plus **tous les programmes de ton Bureau** (tes propres applis comme ColorTweaks). Bouton « Ouvrir », pas de temps de jeu ni de mode jeu pour elles. Clic droit → « Classer comme jeu / comme appli ».
- **Une image pour tout** : images officielles Steam, images du magasin Epic (Fortnite…), et pour tout le reste (launchers, outils, tes applis, Valorant…) une jaquette et un fond générés à partir de l'icône du programme.
- **Bibliothèque** en grille ou en **liste** (taille, temps de jeu, favori, bouton Jouer au survol).
- **Recherche rapide `Ctrl+K`** : tape 2 lettres, Entrée lance le jeu.
- **Captures** : page à part, classées par jour, miniatures des vidéos, **lecteur vidéo intégré** (barre de lecture, avance de 5 s avec les flèches, plein écran).
- **Mode jeu (RAM)** : pendant une partie, Lumen ferme complètement son interface (le moteur d'affichage WebView2 prend ~110 des ~120 Mo) et ne garde qu'un petit gardien invisible d'environ 10 Mo qui compte le temps de jeu, puis rouvre Lumen quand tu quittes le jeu. Rouvrir Lumen.exe pendant la partie le ramène tout de suite, sans perdre la session. Réduire Lumen pendant une partie y passe aussi au bout de 20 s. Réglable dans Réglages → Performance.

### Toujours là
- **Statistiques** : aujourd'hui / 7 j / 30 j / total, temps par jeu, récap du mois, habitudes par heure, stockage, dernières sessions. Le temps de jeu est mesuré automatiquement (même lancé depuis Steam/Epic) et le temps Steam est importé.
- **Clips légers** (bouton dans la barre de gauche) : compresse tes clips en AV1 pour qu'ils prennent jusqu'à ~90 % de place en moins. Surveille `Vidéos\Overwolf\Outplayed`, `Vidéos\NVIDIA`, `Vidéos\Medal`, `Vidéos\SteelSeries Moments`, `Vidéos\Discord Clips`, `Vidéos\Captures` (+ tes dossiers). Chaque nouveau clip est compressé une fois fini (taille stable 30 s), jamais pendant un jeu, en priorité basse. Toutes les pistes audio sont gardées, jamais au-dessus de 1440p ni des images/s d'origine. Le résultat est vérifié avec ffprobe (même durée à 1 s près, lisible jusqu'au bout) avant que l'original parte à la Corbeille (ou option « garder les originaux »). Bouton « Compresser tous les clips existants » avec progression et Go gagnés. Qualité Léger / Équilibré / Beau (cq 38 / 34 / 28). Encodeur : av1_nvenc → hevc_nvenc → Intel QSV → AMD AMF → SVT-AV1. Nécessite ffmpeg : `winget install Gyan.FFmpeg` (trouvé dans le PATH ou dans `WinGet\Packages`).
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
