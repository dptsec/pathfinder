package pathfinder

import "testing"

func TestJob_checkError(t *testing.T) {
	config := NewConfig()
	config.Rate = 10
	config.StopError = true
	job := NewJob(config)

	job.Attempts = 60
	job.ErrorCounter = 50

	if !job.checkError() {
		t.Fatalf("expected checkError to return true when error ratio is high")
	}

	job.ErrorCounter = 10
	if job.checkError() {
		t.Fatalf("expected checkError to return false when error ratio is low")
	}
}

func TestJob_checkErrorDisabled(t *testing.T) {
	config := NewConfig()
	job := NewJob(config)

	job.Attempts = 100
	job.ErrorCounter = 100

	if job.checkError() {
		t.Fatalf("expected checkError to be false when StopError is disabled")
	}
}
