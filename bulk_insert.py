from faker import Faker
import requests
import time

fake = Faker("en_IN")   # Indian-style names; choose "en_US" if you want US style
URL = "http://localhost:8080/RegisterUser"

for i in range(20):
    name = fake.name()
    email = fake.unique.email()      # ensures unique realistic emails
    password = fake.password(length=12)
    dob = fake.date_of_birth(minimum_age=18, maximum_age=45).strftime("%Y-%m-%d")

    payload = {
        "name": name,
        "email": email,
        "password": password,
        "dob": dob,
        "role": "user"
    }

    try:
        response = requests.post(URL, json=payload)
        print(f"[{i+1}/20] {name} → {email} → Status {response.status_code}")
    except Exception as e:
        print(f"Error at {i+1}: {e}")

    # time.sleep(0.05)  