package main

import (
	"fmt"
	"time"
)

// BUNLARI DERLEYIP TOPARLAYACAK BİR ŞEYE İHTİYACIMIZ VAR. HER ŞEYİ YAZDIKTAN SONRA EKLEDİK.
// * TeamMember interface'i, ekibe dahil olacak tüm yapıların sahip olması gereken metodları tanımlar.
// * Böylece "Developer, Manager, Employee" gibi türler, aynı takım içinde ortak bir davranış sunabilir.
type TeamMember interface {
	PrintName()
	PrintDetails()
}

// ! Employee -> Start
// * Employee yapısı, tüm çalışanlar için temel bilgileri tutar.
type Employee struct {
	FirstName, LastName string
	Dob                 time.Time //* Date Of Birthday
	JobTitle, Location  string
}

// * PrintName → Çalışanın adını ve soyadını yazdırır.
func (e *Employee) PrintName() {
	fmt.Printf("%s %s\n", e.FirstName, e.LastName)
}

// * PrintDetails → Çalışanın detaylı bilgilerini yazdırır.
func (e *Employee) PrintDetails() {
	fmt.Printf("Date of Birth: %s, JobTitle: %s, Location: %s\n", e.Dob.String(), e.JobTitle, e.Location)
}

//! Employee -> End

// ! Developer -> Start
// * Developer yapısı içerisine "Employee" "embedd" edilerek "Employee'dan" özellikler devralır.
// * Developer'a özel "skills" alanını içerir.
type Developer struct {
	Employee          //?type embedding for composition (GO OBJECT COMPOSITION YAPIYOR VE BUNU TYPE EMBEDDING İLE YAPAR.)
	Skills   []string //* Developer'ın TEKNİK YETENEKLERİNİ tutar.
}

// * Developer'ın PrintDetails metodu "override" edilir. Yani gömülü employee'nin printdetails'i yerine bu kullanılır. Developer'a bağlı bir PrintDetails.
func (d Developer) PrintDetails() {

	d.Employee.PrintDetails()

	fmt.Println("Technical skills:")
	for _, v := range d.Skills { //* Developer'ın tüm yetenekleri listelenir.
		fmt.Println(v)
	}
}

// ! Developer -> End

// ! Manager -> Start
// * Manager yapısı, Employee'yi embedd eder ve yöneticinin projelerini ve yönettiği lokasyonları içerir.
type Manager struct {
	Employee
	Projects  []string //Manager'ın tuttuğu değer
	Locations []string //Manager'ın tuttuğu değer
}

// * Manager'a özel PrintDetails metodu
func (m Manager) PrintDetails() {

	m.Employee.PrintDetails() //* Temel çalışan bilgileri yazdırılır.

	fmt.Println("PROJECTS: ")
	for _, v := range m.Projects { //* Yönettiği projeler yazdırılır.
		fmt.Println(v)
	}

	fmt.Println("MANAGING TEAMS FOR THE LOCATIONS:")
	for _, v := range m.Locations { //* Yönettiği lokasyonlar yazdırılır.
		fmt.Println(v)
	}
}

// ! Manager -> End

// ! Team -> Start
// * Team → Bir ekibin adı, açıklaması ve üyeleri bulunur.
type Team struct {
	Name, Description string
	TeamMembers       []TeamMember // ! "Interface" sayesinde heterojen liste kullanılabilir
}

func (t Team) PrintTeamDetails() {
	fmt.Printf("Team: %s - %s\n", t.Name, t.Description)
	fmt.Println("DETAILS OF THE TEAM MEMBERS: ")
	for _, v := range t.TeamMembers {
		v.PrintName()
		v.PrintDetails()
	}
}

// ! Team -> End

func main() {

	//* DEVELOPER OLUŞTURULUR.
	ahmet := Developer{
		Employee: Employee{
			FirstName: "Ahmet",
			LastName:  "HeadHunter",
			Dob:       time.Date(1965, time.February, 18, 0, 0, 0, 0, time.UTC),
			JobTitle:  "Security Software Engineer",
			Location:  "New York",
		},
		Skills: []string{"Go", "Rust", "Python"},
	}

	ayse := Developer{
		Employee: Employee{
			FirstName: "Ayse",
			LastName:  "Hunters",
			Dob:       time.Date(1991, time.May, 18, 0, 0, 0, 0, time.UTC),
			JobTitle:  "Front End Software Engineer",
			Location:  "Santa Clara",
		},
		Skills: []string{"Reactjs", "Next.js", "CSS"},
	}

	murtaza := Manager{
		Employee: Employee{
			FirstName: "Murtaza",
			LastName:  "Can",
			Dob:       time.Date(1985, time.May, 21, 0, 0, 0, 0, time.UTC),
			JobTitle:  "Program Manager",
			Location:  "Istanbul",
		},
		Projects:  []string{"CRM", "E-Commerce"},
		Locations: []string{"San Francisco", "Santa Clara"},
	}
	team := Team{
		"Security",
		"Security App Development Team",
		[]TeamMember{&ahmet, &ayse, &murtaza},
	}
	team.PrintTeamDetails()
}
