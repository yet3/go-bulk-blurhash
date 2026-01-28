package main

import (
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path"
	"strings"
	"time"

	"github.com/buckket/go-blurhash"
)

type WorkerParams struct {
	ctx           context.Context
	workerIdx     int
	outputDirPath string
	jobsCh        <-chan Job
	resultsCh     chan<- JobResult
	cancel        context.CancelFunc

	xComponents   int
	yComponents   int
	previewWidth  int
	previewHeight int
}

func worker(params WorkerParams) {
	ctx := params.ctx
	workerIdx := params.workerIdx
	outputDirPath := params.outputDirPath
	jobsCh := params.jobsCh
	resultsCh := params.resultsCh
	cancel := params.cancel

	for job := range jobsCh {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d stopping early\n", workerIdx)
			return
		default:
			err := func() error {
				start := time.Now()
				fmt.Printf("[%d]: Started generating blurhash for %s\n", workerIdx, job.FileSrc)

				file, fileErr := os.Open(job.FileSrc)
				if fileErr != nil {
					return fmt.Errorf("Error opening file: %s\n", fileErr)
				}
				defer file.Close()

				if ctxErr := ctx.Err(); ctxErr != nil {
					return ctxErr
				}

				var img image.Image
				var imgErr error
				if fileName := file.Name(); fileName[len(fileName)-3:] == "png" {
					img, imgErr = png.Decode(file)
				} else {
					img, imgErr = jpeg.Decode(file)
				}

				if imgErr != nil {
					return fmt.Errorf("Error decoding file: %s\n", imgErr)
				}

				if ctxErr := ctx.Err(); ctxErr != nil {
					return ctxErr
				}

				hash, hashErr := blurhash.Encode(params.xComponents, params.yComponents, img)
				if hashErr != nil {
					return fmt.Errorf("Error generating blurhash: %s\n", hashErr)
				}

				if ctxErr := ctx.Err(); ctxErr != nil {
					return ctxErr
				}

				imgRect := img.Bounds()

				imgW := params.previewWidth
				imgH := params.previewHeight
				if imgH == 0 {
					aspectRatio := float32(imgRect.Dy()) / float32(imgRect.Dx())
					imgH = int(float32(imgW) * aspectRatio)
				} else if imgW == 0 {
					aspectRatio := float32(imgRect.Dx()) / float32(imgRect.Dy())
					imgW = int(float32(imgH) * aspectRatio)
				}

				hashImg, hashImgErr := blurhash.Decode(hash, imgW, imgH, 1)

				if hashImgErr != nil {
					return fmt.Errorf("Error generating blurhash image: %s\n", hashImgErr)
				}

				hashImgFile, hashImgFileErr := os.Create(path.Join(outputDirPath, strings.ReplaceAll(job.Filename, ".png", ".jpg")))
				if hashImgFileErr != nil {
					return fmt.Errorf("Error creating blurhash image file: %s\n", hashImgFileErr)
				}
				defer hashImgFile.Close()

				if ctxErr := ctx.Err(); ctxErr != nil {
					return ctxErr
				}

				jpegEncodeErr := jpeg.Encode(hashImgFile, hashImg, nil)
				if jpegEncodeErr != nil {
					return fmt.Errorf("Error writing blurhash image into file: %s\n", jpegEncodeErr)
				}

				fmt.Printf("[%d]: Finished generating blurhash for %s in %s\n", workerIdx, job.FileSrc, time.Since(start))

				resultsCh <- JobResult{Job: job, Hash: hash}
				return nil
			}()

			if err != nil {
				if err != context.Canceled {
					fmt.Printf("Worker %d error: %v\n", workerIdx, err)
				}
				cancel()
				return
			}
		}

	}
}
