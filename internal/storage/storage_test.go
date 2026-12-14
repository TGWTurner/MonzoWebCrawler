package storage

import "testing"

func TestAddVisited_AddsToAndReturnsVisitedUrls(t *testing.T) {
	// Setup
	storage := MakeStorage()

	link1 := "link1"
	link2 := "link2"

	// Act
	storage.AddVisited(link1)
	storage.AddVisited(link2)

	actualLinks := storage.GetVisited()

	// Assert
	expectedLinks := []string{link1, link2}

	if len(actualLinks) != len(expectedLinks) {
		t.Errorf("Got %d links, Expected %d links", len(actualLinks), len(expectedLinks))
	}

	for _, expectedLink := range expectedLinks {
		if _, exists := actualLinks[expectedLink]; !exists {
			t.Errorf("Got no link, Expected to find link %s", expectedLink)
		}
	}
}

func TestAddVisited_MaintainsUniqueness(t *testing.T) {
	// Setup
	storage := MakeStorage()

	link1 := "link1"

	// Act
	storage.AddVisited(link1)
	storage.AddVisited(link1)

	actualLinks := storage.GetVisited()

	// Assert

	if len(actualLinks) != 1 {
		t.Errorf("Got %d links, Expected 1 link", len(actualLinks))
	}

	if _, exists := actualLinks[link1]; !exists {
		t.Errorf("Got no link, Expected to find link %s", link1)
	}
}

func TestCheckVisited_ReturnsTrueWhenLinkPresent(t *testing.T) {
	// Setup
	storage := MakeStorage()

	link1 := "link1"

	// Act
	storage.AddVisited(link1)
	exists := storage.CheckVisited(link1)

	// Assert

	if !exists {
		t.Errorf("Got that link doesnt exist in storage, Expected link to exist")
	}
}

func TestCheckVisited_ReturnsFalseWhenLinkNotPresent(t *testing.T) {
	// Setup
	storage := MakeStorage()

	link1 := "link1"

	// Act
	exists := storage.CheckVisited(link1)

	// Assert
	if exists {
		t.Errorf("Got that link exists in storage, Expected link not to exist", exists)
	}
}

func TestAddVisited_ConcurrentSafe()
