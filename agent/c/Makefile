CC=gcc
CFLAGS=-std=c11 -O2 -Wall -Wextra -Werror
LDLIBS=-lcurl
all: apex-agent
apex-agent: agent.c
	$(CC) $(CFLAGS) -o $@ $< $(LDLIBS)
clean:
	rm -f apex-agent
