package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var defaultFile = "data/input.txt"
var baseDir = "data"
var outDir = "out"
var defaultExt = ".txt"

func main() {

	chargerConfig("config.txt")
	os.MkdirAll(outDir, 0755)

	choix := ""

	for {
		fmt.Println("")
		fmt.Println("--- MENU ---")
		fmt.Println("A. Analyse fichier")
		fmt.Println("B. Multi-fichiers")
		fmt.Println("C. Wikipedia")
		fmt.Println("D. Processus")
		fmt.Println("Q. Quitter")
		fmt.Print("Choix : ")
		fmt.Scan(&choix)

		choix = strings.ToUpper(choix)

		if choix == "Q" {
			fmt.Println("Au revoir")
			break
		}
		if choix == "A" {
			analyseFichier()
		}
		if choix == "B" {
			multiFichiers()
		}
		if choix == "C" {
			wikipedia()
		}
		if choix == "D" {
			processus()
		}
	}
}

func chargerConfig(chemin string) {

	data, err := os.ReadFile(chemin)
	if err != nil {
		fmt.Println("pas de config trouvee on continue")
		return
	}

	lignes := strings.Split(string(data), "\n")

	for i := 0; i < len(lignes); i++ {
		ligne := strings.TrimSpace(lignes[i])
		parties := strings.Split(ligne, "=")

		if len(parties) == 2 {
			if parties[0] == "default_file" {
				defaultFile = parties[1]
			}
			if parties[0] == "base_dir" {
				baseDir = parties[1]
			}
			if parties[0] == "out_dir" {
				outDir = parties[1]
			}
			if parties[0] == "default_ext" {
				defaultExt = parties[1]
			}
		}
	}
}

func analyseFichier() {

	var nomFichier string
	fmt.Print("entrez le nom du fichier : ")
	fmt.Scan(&nomFichier)

	infos, err := os.Stat(nomFichier)
	if err != nil {
		fmt.Println("le fichier existe pas ou erreur")
		return
	}

	taille := infos.Size()
	fmt.Println("Taille :", taille, "octets")

	contenu, err2 := os.ReadFile(nomFichier)
	if err2 != nil {
		fmt.Println("erreur lecture")
		return
	}

	texte := string(contenu)

	lignes := strings.Split(texte, "\n")
	nbLignes := len(lignes)
	fmt.Println("Lignes :", nbLignes)

	mots := strings.Fields(texte)
	nbMots := len(mots)
	fmt.Println("Mots :", nbMots)
}

func multiFichiers() {

	fichiers, err := os.ReadDir(baseDir)
	if err != nil {
		fmt.Println("erreur dossier introuvable")
		return
	}

	rapport := ""

	for i := 0; i < len(fichiers); i++ {
		f := fichiers[i]
		nom := f.Name()
		if strings.HasSuffix(nom, defaultExt) {
			rapport = rapport + nom + "\n"
		}
	}

	cheminRapport := outDir + "/report.txt"
	err2 := os.WriteFile(cheminRapport, []byte(rapport), 0644)
	if err2 != nil {
		fmt.Println("erreur sauvegarde rapport")
		return
	}

	fmt.Println("rapport genere dans", cheminRapport)
}

func wikipedia() {

	var article string
	fmt.Print("quel article wikipedia : ")
	fmt.Scan(&article)

	url := "https://fr.wikipedia.org/wiki/" + article

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("erreur pas de connexion ?")
		return
	}

	doc, err2 := goquery.NewDocumentFromReader(resp.Body)
	if err2 != nil {
		fmt.Println("erreur parsing html")
		return
	}

	texteTotal := ""

	doc.Find("p").Each(func(i int, s *goquery.Selection) {
		texteTotal = texteTotal + s.Text() + "\n"
	})

	nomFichier := outDir + "/wiki_" + article + ".txt"
	os.WriteFile(nomFichier, []byte(texteTotal), 0644)

	fmt.Println("sauvegarde dans", nomFichier)

	resp.Body.Close()
}

func processus() {

	fmt.Println("1. Lister les processus")
	fmt.Println("2. Tuer un processus")
	fmt.Print("votre choix : ")

	var choix string
	fmt.Scan(&choix)

	if choix == "1" {

		if runtime.GOOS == "windows" {
			cmd := exec.Command("tasklist")
			out, err := cmd.Output()
			if err != nil {
				fmt.Println("erreur")
				return
			}
			fmt.Println(string(out))
		} else {
			cmd := exec.Command("ps", "-Ao", "pid,comm")
			out, err := cmd.Output()
			if err != nil {
				fmt.Println("erreur")
				return
			}
			fmt.Println(string(out))
		}

	} else if choix == "2" {

		var pid string
		fmt.Print("entrez le PID : ")
		fmt.Scan(&pid)

		fmt.Print("vous etes sur ? (yes/no) : ")
		var confirm string
		fmt.Scan(&confirm)

		if confirm == "yes" {
			if runtime.GOOS == "windows" {
				cmd := exec.Command("taskkill", "/PID", pid, "/F")
				err := cmd.Run()
				if err != nil {
					fmt.Println("erreur impossible de tuer le processus")
				} else {
					fmt.Println("processus termine")
				}
			} else {
				cmd := exec.Command("kill", "-9", pid)
				err := cmd.Run()
				if err != nil {
					fmt.Println("erreur impossible de tuer le processus")
				} else {
					fmt.Println("processus termine")
				}
			}
		} else {
			fmt.Println("annule")
		}

	} else {
		fmt.Println("choix invalide")
	}
}