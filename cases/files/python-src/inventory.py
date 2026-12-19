"""Small stock report. Importing this module only defines names."""

LOW_STOCK = 5
PRICES = {"bolt": 0.25, "nut": 0.1, "washer": 0.05}


def load(lines):
    stock = {}
    for line in lines:
        name, count = line.split(",")
        stock[name.strip()] = int(count)
    return stock


def low(stock, limit=LOW_STOCK):
    return sorted(name for name, count in stock.items() if count < limit)


def value(stock):
    return round(sum(PRICES.get(name, 0) * count for name, count in stock.items()), 2)


def main():
    stock = load(["bolt, 40", "nut, 3", "washer, 120"])
    print(f"low: {', '.join(low(stock))}; value: {value(stock)}")


if __name__ == "__main__":
    main()
