### Assignment 2 - Generic Concurrent Web Server
Name: Arlan Tulegenov \
Course: Advanced Programming \
Assignment: 2 - Generic Concurrent Web Server 

# Prerequisites
Go 1.21 or higher \
Terminal/Command Prompt 

# Curl testing
curl -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"payload": "task 1"}' \
curl -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"payload": "task 2"}' \
curl -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"payload": "task 3"}' 

# View tasks
curl http://localhost:8080/tasks 

# View specific task
curl http://localhost:8080/tasks/task-1 

# View stats
curl http://localhost:8080/stats 
