class BrowserHistory:
    def __init__(self, homepage: str):
        self.history = [homepage]
        self.current = 0

    def visit(self, url: str) -> None:
        if self.current < len(self.history) - 1:
            self.history = self.history[: self.current + 1]
            self.current = len(self.history) - 1

        self.history.append(url)
        self.current += 1

    def back(self, steps: int) -> str:
        self.current -= min(steps, self.current)
        return self.history[self.current]

    def forward(self, steps: int) -> str:
        self.current += steps if (steps + self.current) < len(self.history) else len(self.history) - self.current - 1
        return self.history[self.current]
