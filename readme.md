# How to Run

Credit and Debit system

## Setup database

```bash
docker compose up -d
```

## Usage

Run Server
```python
go run main.go
```

Run unit test
```python
go test
```

List Endpoint
```
- Create user ( before do debit and credit)
curl -X POST http://localhost:8080/api/users \
-H "Content-Type: application/json" \
-d '{"username": "johndoe"}'

- Credit
curl -X POST http://localhost:8080/api/transactions/credit \
-H "Content-Type: application/json" \
-d '{"user_id": 1, "amount": 100000}'

- Debit
curl -X POST http://localhost:8080/api/transactions/debit \
-H "Content-Type: application/json" \
-d '{"user_id": 1, "amount": 50000}'
```

## Answer
Bagaimana Anda memastikan bahwa operasi kredit dan debit bersifat atomic?
- Menggunakan Pesimistic Locking di level database dengan database transaction, dengan select for update sebuah row akan di kunci sehingga database yang tersimpan atau terupdate bersifat atomic

Jelaskan potensi race condition yang mungkin terjadi dalam sistem ini dan bagaimana Anda mengatasinya?
- Potensi terbesar ada pada update balance ketika transaction dijalankan secara concurrent karena ada operasi penjumlahan balance ketika transaksi terjadi, sehingga untuk memastikan tidak terjadi race condition diimplementasikan databse transaction dengan melakukan locking pada table balance, sehingga  meskipun ada 10 operasi conccurent maka selama row tersebut di lock maka operasi lain harus menunggu sampai row tersebut di release, hal ini memastikan data bersifat atomic


Bagaimana Anda akan mengimplementasikan rollback mekanisme jika terjadi kegagalan di tengah proses transaksi?
-  untuk memastikan rollback mechanism berjalan sesuai, saya menjalan query query yang berkaitan kedalam sebuah transaction dan melakukan commit di akhir query terakhir ketika memang semua operasi sukses, selain itu untuk rollback saya execute dengan defer sehingga dipastikan akan tereksesusi ketika ada error dan data belum di commit 