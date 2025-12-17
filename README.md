[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/ZND1-UNW)

# Projet Groupie Tracker : Musica

## Présentation : 

Ce projet est une plateforme web proposant deux mini‑jeux : le Petit Bac et le Blind Test. 

Cette platforme a été construite à l'aide de plusieurs languages :
- **Golang** pour le serveur et le code général
- **HTML & CSS** pour les pages web
- **JavaScript** pour assurer la communication du WebSocket
Ce système (WebSocket) permet d’envoyer et de recevoir des messages en **temps réel**, ce qui est indispensable pour gérer les **rounds**, les **réponses** et les **scores** de plusieurs joueurs **simultanément**.

Le projet utilise également une **API** musicale (de Deezer) pour récupérer des musiques aléatoires dans le **Blind Test**. L’**API** sert uniquement à obtenir les titres, artistes ou extraits nécessaires au jeu. 

De plus, une **base de données** a été utilisée pour stocker de manière durable certaines informations du site, notamment les infomrations relatives à l'**authentification**. 


## Tuto d'instalation

Pour vous permettre de tester ce projet vous devez suivre les étapes suivantes :
-  Ouvrez VSCode et selectionnez le dossier dans lequel vous shouaitez installer les fichiers
-  Ouvrez le terminal intégré et faite ma commance "git cloen [lien github du projet]"
-  Après l'instalation des fichiers, faites la commande "go mod tidy" au même endroit, pour vérifier et compléter les dépendances necessaires
-  Puis la commande "go get github.com/gorilla/websocket" afin d'installer la bibliothèque WebSocket
-  Enfin, vous n'avez plus qu'à faire la commande "go run ." et vous rendre sur votre navigateur sur l'adresse "http://127.0.0.1:8000"

Maintenant amusez-vous !


## Guide du jeu : 

L’utilisation du site commence par une étape d’**authentificatio**n. L’utilisateur peut soit s’**inscrire** en créant un compte avec une adresse mail et un mot de passe, soit simplement se **connecter** s’il possède déjà un compte. 
Cette étape permet d’associer chaque joueur à une identité unique et de garantir une meilleure gestion des parties, des scores et de la participation. 
Une fois connecté, l’utilisateur choisit un pseudo qui sera affiché dans les jeux et visible par les autres joueurs.

Après cette étape, l’utilisateur accède à une page où il peut faire le choix de **créer une salle** ou en **rejoindre** une (déjà créee bien sûr) aveec un code de "salle" qui lui sera donné autmatiquement. 
A l'issu de cette étape, le joueur arrive sur une page où il devra choisir l'un des jeux proposé, comme le Petit Bac ou le Blind Test. 
Une fois le jeu choisi, il est automatiquement redirigé vers une salle de jeu (room) correspondant à une partie en cours ou prête à démarrer. 
Le navigateur ouvre alors une connexion **WebSocket** avec le serveur.

Dans le **Petit Bac**, le serveur envoie une lettre aléatoire aux joueurs qui doivent remplir leurs réponses avant la fin du temps imparti. Le serveur récupère ensuite les réponses, calcule les points et renvoie les scores mis à jour. 

Dans le **Blind Test**, le serveur récupère une musique via l’API, lance le round et attend les réponses des joueurs. Les points sont attribués en fonction de la rapidité, puis les scores sont mis à jour instantanément. 

À la fin d’une partie, les joueurs voient leur **classement final** et peuvent revenir au menu pour choisir un **autre jeu** ou **recommencer une partie**.

ATTENTION : Pour une meilleure expérience utilisateurs, ne pas naviguer avec les flèches "retour" du navigateur, ne modifiez également pas les liens manuellement !


## Utilisation d'IA respectueuse CONCERNANT MARJANE : 

1. Goroutines dans le handler du Petit Bac : Une goroutine est une fonction qui s’exécute en parallèle du reste du programme, sans bloquer l’exécution principale.
Dans notre projet, elles sont utilisées pour surveiller le délai de reponse ou/et si un joueur a répondu en premier.

2. Index dans le template point.html du Petit Bac : l’utilisation de l’index dans les templates m’a permis d’associer correctement chaque information au bon joueur. Grâce à l’index, le programme sait à quel joueur appartiennent les points, le nom et la réponse d’un tour donné. Pas d'index pour un jeu multijoueur = mauvaise réponse attribuer a chaque.

3. Web Socket en général + js : j’ai utilisé l’IA principalement pour comprendre l’architecture WebSocket, car il existe très peu de ressources claires et complètes sur ce sujet, surtout lorsqu’il s’agit de l’implémenter dans un projet Go multijoueur. Les explications trouvées en ligne étaient souvent partielles ou trop techniques. L’IA m’a donc aidée à clarifier la structure globale (Hub, Client, Rooms, messages JSON), à comprendre comment les différentes parties communiquent entre elles, et à saisir le rôle du JS côté client dans la réception et l’envoi des messages. 
