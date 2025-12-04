package cli_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	. "github.com/cloudwalksolutions/gopherlings/src/cli"
)

var _ = Describe("Doctor", func() {
	var (
		out      *bytes.Buffer
		config   Config
		executor *Executor
	)

	BeforeEach(func() {
		out = bytes.NewBufferString("")
		config = Config{
			OutputWriter:       out,
			HomeDir:            os.TempDir(),
			LessonsDir:         filepath.Join(os.TempDir(), "lessons"),
			TemplatesDir:       filepath.Join(os.TempDir(), "templates"),
			LessonPlanFilename: filepath.Join(os.TempDir(), "lesson_plan.yaml"),
		}
		Expect(os.MkdirAll(config.LessonsDir, 0o755)).To(Succeed())
		Expect(os.MkdirAll(config.TemplatesDir, 0o755)).To(Succeed())
		Expect(os.WriteFile(config.LessonPlanFilename, []byte("lessons: []"), 0o644)).To(Succeed())
		var err error
		executor, err = NewExecutor(config)
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func() {
		_ = os.RemoveAll(config.LessonsDir)
		_ = os.RemoveAll(config.TemplatesDir)
		_ = os.Remove(config.LessonPlanFilename)
	})

	It("shows errors if required files and dirs do not exist", func() {
		Expect(os.Remove(config.LessonPlanFilename)).To(Succeed())
		Expect(os.RemoveAll(config.LessonsDir)).To(Succeed())
		Expect(os.RemoveAll(config.TemplatesDir)).To(Succeed())

		err := executor.Doctor()

		Expect(err).NotTo(HaveOccurred())
		Expect(out.String()).To(ContainSubstring(fmt.Sprintf("✘ %s found", config.LessonPlanFilename)))
		Expect(out.String()).To(ContainSubstring(fmt.Sprintf("✘ %s/ directory exists", config.LessonsDir)))
		Expect(out.String()).To(ContainSubstring(fmt.Sprintf("✘ %s/ directory exists", config.TemplatesDir)))
	})

	It("shows errors if .gopherlings is not writable", func() {
		dir := filepath.Join(config.HomeDir, ".gopherlings")
		_ = os.RemoveAll(dir)
		_ = os.MkdirAll(dir, 0o500)

		err := executor.Doctor()

		Expect(err).NotTo(HaveOccurred())
		Expect(out.String()).To(ContainSubstring(fmt.Sprintf("✘ %s writable", dir)))

		_ = os.Chmod(dir, 0o755)
	})

	It("shows error if .gopherlings directory cannot be created", func() {
		dir := filepath.Join(config.HomeDir, ".gopherlings")
		_ = os.RemoveAll(dir)
		_ = os.WriteFile(dir, []byte("I'm not a dir"), 0o644)
		defer os.Remove(dir)

		err := executor.Doctor()

		Expect(err).NotTo(HaveOccurred())
		Expect(out.String()).To(ContainSubstring(fmt.Sprintf("✘ %s directory writable", dir)))
	})

	It("passes if required files and dirs exist", func() {
		_ = os.MkdirAll(config.LessonsDir, 0o755)
		_ = os.MkdirAll(config.TemplatesDir, 0o755)
		_ = os.WriteFile(config.LessonPlanFilename, []byte("test"), 0o644)
		defer os.Remove(config.LessonPlanFilename)

		err := executor.Doctor()

		Expect(err).NotTo(HaveOccurred())
		Expect(out.String()).To(ContainSubstring("✔"))
		Expect(out.String()).NotTo(ContainSubstring("✘"))
	})
})
