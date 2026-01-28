package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/google/uuid"
)

type Job struct {
	ID       string
	FileSrc  string
	Filename string
}

type JobResult struct {
	Hash string
	Job
}

func main() {

	args := os.Args

	if len(args) < 2 {
		log.Fatalf("2nd argument must be a path to an input folder\n")
	}

	if len(args) < 3 {
		log.Fatalf("3rd argument must be a path to an output folder\n")
	}

	imgsDirPath := args[1]
	outputDirPath := args[2]

	workers := 10
	previewWidth := 0
	previewHeight := 0
	xComponents := 4
	yComponents := 4

	for _, arg := range args {
		if strings.HasPrefix(arg, "-workers=") {
			num, err := strconv.Atoi(arg[9:])
			if err != nil {
				log.Fatalf("Invalid -workers option!\n")
			}
			workers = num
		} else if strings.HasPrefix(arg, "-w=") {
			num, err := strconv.Atoi(arg[3:])
			if err != nil {
				log.Fatalf("Invalid -w option!\n")
			}
			previewWidth = num
		} else if strings.HasPrefix(arg, "-h=") {
			num, err := strconv.Atoi(arg[3:])
			if err != nil {
				log.Fatalf("Invalid -h option!\n")
			}
			previewHeight = num
		} else if strings.HasPrefix(arg, "-x=") {
			num, err := strconv.Atoi(arg[3:])
			if err != nil {
				log.Fatalf("Invalid -x option!\n")
			}
			xComponents = num
		} else if strings.HasPrefix(arg, "-y=") {
			num, err := strconv.Atoi(arg[3:])
			if err != nil {
				log.Fatalf("Invalid -y option!\n")
			}
			yComponents = num
		}
	}

	if previewWidth == 0 && previewHeight == 0 {
		previewWidth = 480
	}

	dirEntries, dirErr := os.ReadDir(imgsDirPath)
	if dirErr != nil {
		log.Fatalf("Error reading dir: %s\n", dirErr)
	}

	jobs := []Job{}
	for _, entry := range dirEntries {
		filename := entry.Name()

		matched, err := regexp.MatchString(".(png|jpe?g)$", filename)

		if matched && err == nil {
			jobs = append(jobs, Job{
				ID:       uuid.NewString(),
				Filename: filename,
				FileSrc:  path.Join(imgsDirPath, filename)})
		}
	}

	outputDirErr := os.MkdirAll(outputDirPath, 0755)
	if outputDirErr != nil {
		log.Fatalf("Error creating results dir: %s\n", outputDirErr)
	}

	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nShutting down...")
		cancel()
	}()

	jobsCh := make(chan Job, 100)
	resultsCh := make(chan JobResult)
	wg := &sync.WaitGroup{}

	for idx := range workers {
		wg.Go(func() {
			worker(WorkerParams{
				ctx:           ctx,
				workerIdx:     idx,
				outputDirPath: outputDirPath,
				jobsCh:        jobsCh,
				resultsCh:     resultsCh,
				cancel:        cancel,

				previewWidth:  previewWidth,
				previewHeight: previewHeight,
				xComponents:   xComponents,
				yComponents:   yComponents,
			})
		})
	}

	go func() {
		for _, job := range jobs {
			if ctx.Err() != nil {
				break
			}
			jobsCh <- job
		}
		close(jobsCh)
	}()

	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	fileContent := strings.Builder{}
	idx := 0
	for result := range resultsCh {
		fmt.Fprintf(&fileContent, "[%d]: %s\n", idx, result.FileSrc)
		fmt.Fprintf(&fileContent, "\t-> %s\n", result.Hash)
		fmt.Fprintf(&fileContent, "\t-> %s\n", path.Join(outputDirPath, result.Filename))

		fileContent.WriteString("\n")
		idx++
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		return
	}

	writeErr := os.WriteFile(path.Join(outputDirPath, "results.txt"), []byte(fileContent.String()), 0644)

	if writeErr != nil {
		log.Fatalf("Error while writing the results: %s\n", writeErr)
	}

	fmt.Printf("Written results to %s\n", outputDirPath)
}
