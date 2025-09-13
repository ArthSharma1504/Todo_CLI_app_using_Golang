# 📝 Go To-Do CLI

A simple **Command Line To-Do List App** built with Go.  
You can **add, list, mark as done, and delete tasks** — all stored in a local `tasks.json` file.  

Perfect beginner-friendly project to learn:
- Go basics (structs, slices, functions)
- File handling (JSON persistence)
- CLI development

---

## 🚀 Features
- Add new tasks  
- List all tasks  
- Mark tasks as done ✅  
- Delete tasks ❌  
- Data saved locally in `tasks.json`  

---

## 📂 Project Structure
todo-cli/
│── main.go # CLI command handling
│── tasks.go # Task logic (CRUD operations)
│── tasks.json # Auto-created task storage


---

## ▶️ How to Run

1. **Clone the repo**
   ```bash
   git clone https://github.com/<your-username>/todo-cli.git
   cd todo-cli

2. **Run commands**
    go run main.go add "Learn Go"
    go run main.go add "Build a project"
    go run main.go list
    go run main.go done 1
    go run main.go delete 2
