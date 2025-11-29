package main

import (
	"fmt"
	"time"

	"modules/profile/model"
	"modules/profile/repository"
)

func main() {

}

func saveProfile(profileRepository repository.ProfileRepository) {
	var p model.Profile
	p.ID = "X1"
	p.FirstName = "Gökhan"
	p.LastName = "Cömert"
	p.Email = "gcancomert@gmail.com"
	p.Password = "12345!"
	p.CreatedAt = time.Now()
	p.UpdateAt = time.Now()

	err := profileRepository.Save(&p)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Profile Saved.")
	}
}

func updateProfile(profileRepository repository.ProfileRepository) {
	var p model.Profile
	p.ID = "X1"
	p.FirstName = "Gökhan"
	p.LastName = "Cömert"
	p.Email = "gcancomertUPDATE@gmail.com"
	p.Password = "3234!"
	p.CreatedAt = time.Now()
	p.UpdateAt = time.Now()

	err := profileRepository.Update("U1", &p)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Profile Saved.")
	}
}

func deleteProfile(profileRepository repository.ProfileRepository) {
	err := profileRepository.Delete("U1")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Profile deleted..")
	}
}

func getProfile(id string, profileRepository repository.ProfileRepository) {
	profile, err := profileRepository.FindByID(id)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(profile.ID)
	fmt.Println(profile.FirstName)
	fmt.Println(profile.LastName)
	fmt.Println(profile.Email)
}

func getProfiles(profileRepository repository.ProfileRepository) {
	profiles, err := profileRepository.FindAll()
	if err != nil {
		fmt.Println(err)
	}

	for _, profile := range profiles {
		fmt.Println("---------------")
		fmt.Println(profile.ID)
		fmt.Println(profile.FirstName)
		fmt.Println(profile.LastName)
		fmt.Println(profile.Email)
	}
}
