// Command clips draws the videos of the demonstration courses.
//
// Everything in them is computed here, so there is nothing to license. It needs
// ffmpeg to compress the pictures and the sound:
//
//	go run ./internal/content/clips -out internal/content/media
//
// The files are part of the repository, so building the site needs neither
// this command nor ffmpeg.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	width, height = 1280, 720
	fps           = 24
	rate          = 48000
)

// clip is one video. draw paints the frame at t seconds over a copy of still.
type clip struct {
	name    string
	seconds int
	still   func(*frame)
	draw    func(f *frame, t float64)
	sound   func(t float64) float64
	poster  float64
	rough   int // how much more to compress, for pictures that change a lot
}

func main() {
	out := flag.String("out", ".", "directory to write to")
	only := flag.String("only", "", "make one clip")
	pictures := flag.Bool("pictures", false, "make the pictures, not the videos")
	flag.Parse()
	log.SetFlags(0)
	for _, c := range []clip{moon(), bridge(), sound()} {
		if *only != "" && c.name != *only {
			continue
		}
		make := c.make
		if *pictures {
			make = c.pictures
		}
		if err := make(*out); err != nil {
			log.Fatalf("%s: %v", c.name, err)
		}
	}
}

func (c clip) make(out string) error {
	tmp, err := os.MkdirTemp("", "clip")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	wav := filepath.Join(tmp, "sound.wav")
	if err := c.writeSound(wav); err != nil {
		return err
	}
	raw := []string{"-hide_banner", "-loglevel", "error", "-y", "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", fmt.Sprintf("%dx%d", width, height), "-r", fmt.Sprint(fps), "-i", "-", "-i", wav}
	base := filepath.Join(out, c.name)
	args := append(raw,
		// Bit-exact files, with the index in front, so that a browser can start
		// and seek after a few range requests.
		"-map", "0:v", "-map", "1:a", "-c:v", "libvpx-vp9", "-crf", fmt.Sprint(37+c.rough), "-b:v", "0", "-g", fmt.Sprint(2*fps), "-row-mt", "1", "-cpu-used", "2", "-pix_fmt", "yuv420p", "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-c:a", "libopus", "-b:a", "48k", "-ac", "1", "-fflags", "+bitexact", "-cues_to_front", "1", "-shortest", base+".webm",
		"-map", "0:v", "-map", "1:a", "-c:v", "libx264", "-preset", "slow", "-crf", fmt.Sprint(27+c.rough/2), "-g", fmt.Sprint(2*fps), "-pix_fmt", "yuv420p", "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-c:a", "aac", "-b:a", "64k", "-ac", "1", "-fflags", "+bitexact", "-movflags", "+faststart", "-shortest", base+".mp4",
	)
	cmd := exec.Command("ffmpeg", args...)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	back := newFrame()
	c.still(back)
	f := newFrame()
	for i := range c.seconds * fps {
		copy(f.pix, back.pix)
		c.draw(f, float64(i)/fps)
		if _, err := in.Write(f.pix); err != nil {
			break
		}
	}
	in.Close()
	if err := cmd.Wait(); err != nil {
		return err
	}
	return c.pictures(out)
}

func (c clip) pictures(out string) error {
	base := filepath.Join(out, c.name)
	f := newFrame()
	c.still(f)
	c.draw(f, c.poster)
	if err := poster(f, base+".webp", "scale=960:540:flags=lanczos"); err != nil || c.name != "moon" {
		return err
	}
	return phases(base + "-phases.webp")
}

// poster writes a frame as a small picture.
func poster(f *frame, file, filter string) error {
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", fmt.Sprintf("%dx%d", width, height), "-i", "-", "-vf", filter, "-c:v", "libwebp", "-quality", "62", "-compression_level", "6", "-frames:v", "1", file)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	in.Write(f.pix)
	in.Close()
	return cmd.Wait()
}

// writeSound writes the sound as a WAV file with one channel of 16 bits.
func (c clip) writeSound(file string) error {
	n := c.seconds * rate
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()
	io.WriteString(f, "RIFF")
	binary.Write(f, binary.LittleEndian, uint32(36+2*n))
	io.WriteString(f, "WAVEfmt ")
	binary.Write(f, binary.LittleEndian, []uint32{16, 1 | 1<<16, rate, 2 * rate, 2 | 16<<16})
	io.WriteString(f, "data")
	binary.Write(f, binary.LittleEndian, uint32(2*n))
	data := make([]int16, n)
	for i := range data {
		t := float64(i) / rate
		edge := min(1, t/0.8, (float64(c.seconds)-t)/1.5)
		data[i] = int16(32767 * 0.35 * smooth(edge) * c.sound(t))
	}
	return binary.Write(f, binary.LittleEndian, data)
}

// note is a soft tone that starts at a time and fades.
func note(t, start, freq, length float64) float64 {
	t -= start
	if t < 0 || t > length {
		return 0
	}
	attack := smooth(min(1, t/0.25))
	fade := math.Exp(-2.6 * t / length)
	return attack * fade * (math.Sin(2*math.Pi*freq*t) + 0.28*math.Sin(4*math.Pi*freq*t) + 0.1*math.Sin(6*math.Pi*freq*t)) / 1.4
}

// tune plays notes one after the other, over and over.
func tune(t, every float64, freqs []float64) float64 {
	sum := 0.0
	k := int(t / every)
	for i := max(0, k-4); i <= k; i++ {
		sum += note(t, float64(i)*every, freqs[i%len(freqs)], 4*every)
	}
	return sum / 2.4
}
