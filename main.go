package main

import (
	"fmt"
)

// ------------------- STRUCTS -------------------
type Teacher struct {
	Name    	 	string
	Code    	 	string
	Subjects 		[]string
	HoursAssigned	int
}

type Course struct {
	Name         string
	Code         string
	HoursPerWeek int
}

type Students struct {
	Name 			string
	ID 				string
	EnrolledSubject []string
	TimmetableSlots []string
	MaxEnrollment 	int
}

type Classroom struct {
	Name            string
	Capacity        int
	AllocatedCourse string
}

type TimetableSlot struct {
	CourseCode  string
	TeacherCode string
	RoomName    string
	Day         string
	StartTime   string
	EndTime     string
}

var student []Students

// ------------------- INTERFACES -------------------
type Schedulable interface {
	GetDetails() string
}

type ConflictChecker interface {
	CheckConflict(s TimetableSlot) bool
}

type Reader interface {
	ReadData() []TimetableSlot
}

type Writer interface {
	WriteData(data []TimetableSlot)
}

type TimetableIO interface {
	Reader
	Writer
}

// ------------------- METHODS -------------------
func (s Students) AddStudent() string {
	students := append(student, Students{})

	return s.AddStudent(student)
}


func (t Teacher) CanTeach(course Course) bool {
	for _, sub := range t.Subjects {
		if sub == course.Name {
			return true
		}
	}
	return false
}

func (c *Classroom) Allocate(course Course) {
	c.AllocatedCourse = course.Name
}

func (slot TimetableSlot) Display() string {
	return fmt.Sprintf("%s %s-%s: %s in Room %s by %s", slot.Day, slot.StartTime, slot.EndTime, slot.CourseCode, slot.RoomName, slot.TeacherCode)
}

func (c Course) GetDetails() string {
	return fmt.Sprintf("Course: %s (%s) %d hours/week", c.Name, c.Code, c.HoursPerWeek)
}

func (s TimetableSlot) GetDetails() string {
	return s.Display()
}

// ------------------- SCHEDULER -------------------
type Scheduler struct {
	Teachers   []Teacher
	Courses    []Course
	Classrooms []Classroom
	Slots      []TimetableSlot
}

// Checks conflicts for room or teacher
func (sch *Scheduler) CheckConflict(newSlot TimetableSlot) bool {
	for _, slot := range sch.Slots {
		if slot.Day == newSlot.Day && slot.RoomName == newSlot.RoomName {
			if !(newSlot.EndTime <= slot.StartTime || newSlot.StartTime >= slot.EndTime) {
				return true
			}
		}
		if slot.Day == newSlot.Day && slot.TeacherCode == newSlot.TeacherCode {
			if !(newSlot.EndTime <= slot.StartTime || newSlot.StartTime >= slot.EndTime) {
				return true
			}
		}
	}
	return false
}

func (sch *Scheduler) AddSlot(slot TimetableSlot) {
	if sch.CheckConflict(slot) {
		fmt.Println("Conflict detected:", slot.Display())
		return
	}
	sch.Slots = append(sch.Slots, slot)
	fmt.Println("Added slot:", slot.Display())
}

func (sch *Scheduler) DisplayAll() {
	fmt.Println("----- Timetable -----")
	for _, slot := range sch.Slots {
		fmt.Println(slot.Display())
	}
}

// Reader interface implementation
func (sch *Scheduler) ReadData() []TimetableSlot {
	fmt.Println("Reading timetable data...")
	return sch.Slots
}

// Writer interface implementation
func (sch *Scheduler) WriteData(data []TimetableSlot) {
	fmt.Println("Writing timetable data...")
	for _, slot := range data {
		fmt.Println("Saved:", slot.Display())
	}
}

// ------------------- UTILITY FUNCTIONS -------------------
func FindTeacherByCode(teachers []Teacher, code string) *Teacher {
	for _, t := range teachers {
		if t.Code == code {
			return &t
		}
	}
	return nil
}

func GenerateSampleScheduler() *Scheduler {
	sch := &Scheduler{}

	// Teachers
	sch.Teachers = []Teacher{
		{Name: "Alice", Code: "T01", Subjects: []string{"CS101", "AI201"}},
		{Name: "Bob", Code: "T02", Subjects: []string{"DS102", "CS101"}},
	}

	// Courses
	sch.Courses = []Course{
		{Name: "CS101", Code: "CS101", HoursPerWeek: 3},
		{Name: "AI201", Code: "AI201", HoursPerWeek: 2},
		{Name: "DS102", Code: "DS102", HoursPerWeek: 3},
	}

	// Classrooms
	sch.Classrooms = []Classroom{
		{Name: "A1", Capacity: 50},
		{Name: "B1", Capacity: 40},
	}

	return sch
}

// ------------------- MAIN -------------------
func main() {
	scheduler := GenerateSampleScheduler()

	// Adding slots
	slot1 := TimetableSlot{CourseCode: "CS101", TeacherCode: "T01", RoomName: "A1", Day: "Monday", StartTime: "08:00", EndTime: "10:00"}
	slot2 := TimetableSlot{CourseCode: "DS102", TeacherCode: "T02", RoomName: "B1", Day: "Monday", StartTime: "08:00", EndTime: "10:00"}
	slot3 := TimetableSlot{CourseCode: "AI201", TeacherCode: "T01", RoomName: "A1", Day: "Monday", StartTime: "09:00", EndTime: "11:00"} // conflict

	scheduler.AddSlot(slot1)
	scheduler.AddSlot(slot2)
	scheduler.AddSlot(slot3)

	scheduler.DisplayAll()

	// Demonstrate Reader/Writer
	data := scheduler.ReadData()
	scheduler.WriteData(data)

	// Teacher details
	teacher := FindTeacherByCode(scheduler.Teachers, "T01")
	fmt.Println("Teacher T01 can teach CS101?", teacher.CanTeach(scheduler.Courses[0]))
}
