# Build the report tool. Read with make -n: commands are printed, never run.
CC      ?= cc
CFLAGS  := -O2 -Wall
SOURCES := main.c parse.c report.c
OBJECTS := $(SOURCES:.c=.o)
TARGET  := report

.PHONY: all check dist

all: $(TARGET)

$(TARGET): $(OBJECTS)
	$(CC) $(CFLAGS) -o $@ $^

%.o: %.c
	$(CC) $(CFLAGS) -c $< -o $@

dist: all
	tar -czf $(TARGET).tgz $(TARGET) "README notes.txt"

check: all
	./$(TARGET) --self-test; echo 'checked'
