package lesson6

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Task представляет задание для обработки
type Task struct {
	ID     int
	Source string
	Data   string
}

// Worker обрабатывает задания
type Worker struct {
	ID    int
	wg    *sync.WaitGroup
	mu    sync.Mutex
	stats map[string]int
}

// NewWorker создает нового работника
func NewWorker(id int, wg *sync.WaitGroup) *Worker {
	return &Worker{
		ID:    id,
		wg:    wg,
		stats: make(map[string]int),
	}
}

// ProcessTasks обрабатывает задания из двух источников
func (w *Worker) ProcessTasks(ctx context.Context, in1, in2 <-chan Task) {
	defer w.wg.Done()

	// Локальные переменные для возможности присвоения nil
	localIn1 := in1
	localIn2 := in2

	fmt.Printf("Работник %d начал работу\n", w.ID)

	for {
		// Если оба канала отключены (nil), выходим
		if localIn1 == nil && localIn2 == nil {
			fmt.Printf("Работник %d: все задания обработаны\n", w.ID)
			w.printStats()
			return
		}

		select {
		case task, ok := <-localIn1:
			if !ok {
				// Источник 1 закончился, отключаем эту ветку
				localIn1 = nil
				fmt.Printf("Работник %d: канал in1 отключен\n", w.ID)
				continue
			}
			w.processTask(task, "in1")

		case task, ok := <-localIn2:
			if !ok {
				// Источник 2 закончился, отключаем эту ветку
				localIn2 = nil
				fmt.Printf("Работник %d: канал in2 отключен\n", w.ID)
				continue
			}
			w.processTask(task, "in2")

		case <-ctx.Done():
			fmt.Printf("Работник %d завершил работу по таймауту\n", w.ID)
			w.printStats()
			return
		}

	}
}

func (w *Worker) processTask(task Task, source string) {
	// Имитация обработки задачи
	//time.Sleep(50 * time.Millisecond)  // успеем выполниь все задачи
	time.Sleep(900 * time.Millisecond) // завершимся по таймуту

	w.mu.Lock()
	w.stats[source]++
	w.mu.Unlock()

	fmt.Printf("Работник %d: обработал задание %d из %s \n",
		w.ID, task.ID, source)
}

func (w *Worker) printStats() {
	w.mu.Lock()
	defer w.mu.Unlock()

	stats := make([]string, 0, len(w.stats))
	for source, count := range w.stats {
		stats = append(stats, fmt.Sprintf("  из канала %s: выполнено %d заданий", source, count))
	}
	statsStr := strings.Join(stats, "\n")
	fmt.Printf("Работник %d - статистика:\n%s\n", w.ID, statsStr)

}

// SourceGenerator генерирует задания для канала
func SourceGenerator(name string, count int) <-chan Task {
	ch := make(chan Task)

	go func() {
		for i := 1; i <= count; i++ {
			task := Task{
				ID:     i,
				Source: name,
				Data:   fmt.Sprintf("Задание %s-%d", name, i),
			}
			ch <- task

			// Имитация разной скорости генерации
			if name == "in1" {
				time.Sleep(120 * time.Millisecond)
			} else {
				time.Sleep(180 * time.Millisecond)
			}
		}
		close(ch)
		fmt.Printf("Генератор %s завершил работу (сгенерировано %d заданий)\n", name, count)
	}()

	return ch
}

func NilChanExample() {
	defer func(start time.Time) {
		fmt.Printf("\nВыполнение заняло: %v\n", time.Since(start))
	}(time.Now())

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	fmt.Println("=== Система обработки заданий из двух источников ===")
	fmt.Println()

	var wg sync.WaitGroup

	// Создаем источники с разным количеством заданий
	in1 := SourceGenerator("in1", 8) // 8 заданий, быстрее
	in2 := SourceGenerator("in2", 5) // 5 заданий, медленнее

	// Запускаем работников
	worker1 := NewWorker(1, &wg)
	worker2 := NewWorker(2, &wg)

	wg.Add(2)

	go worker1.ProcessTasks(ctx, in1, in2)
	go worker2.ProcessTasks(ctx, in1, in2)

	// Ждем завершения всех работников
	wg.Wait()

	fmt.Println("\n=== Все работники завершили обработку ===")
}
