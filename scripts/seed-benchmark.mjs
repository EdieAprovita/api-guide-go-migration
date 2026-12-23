// Run with mongosh <URI>/<dedicated-empty-database> --file scripts/seed-benchmark.mjs
if (db.getCollectionNames().length !== 0) {
  throw new Error(`Refusing to seed non-empty database: ${db.getName()}`);
}

const restaurantCount = 10000;
const reviewsPerRestaurant = 5;
const restaurantBatchSize = 500;
const reviewBatchSize = 1000;
const centers = [
  [-99.1332, 19.4326],
  [-118.2437, 34.0522],
  [-74.006, 40.7128],
  [-122.6765, 45.5152],
  [-99.1332, 19.4326],
];
const cuisines = ["Mexican", "Mediterranean", "American", "Italian", "Asian"];
const baseTime = new Date("2025-01-01T00:00:00Z");
const restaurantIds = [];

for (let start = 0; start < restaurantCount; start += restaurantBatchSize) {
  const batch = [];
  for (let i = start; i < Math.min(start + restaurantBatchSize, restaurantCount); i++) {
    const [longitude, latitude] = centers[i % centers.length];
    const longitudeOffset = (((i * 7919) % 10000) / 10000 - 0.5) * 0.3;
    const latitudeOffset = (((i * 104729) % 10000) / 10000 - 0.5) * 0.3;
    const id = new ObjectId();
    restaurantIds.push(id);
    batch.push({
      _id: id,
      restaurantName: `Baseline Restaurant ${String(i).padStart(5, "0")}`,
      address: `Synthetic address ${i}`,
      location: { type: "Point", coordinates: [longitude + longitudeOffset, latitude + latitudeOffset] },
      cuisine: [cuisines[i % cuisines.length]],
      contact: [],
      budget: i % 2 === 0 ? "moderate" : "affordable",
      rating: 0,
      numReviews: 0,
      reviews: [],
      createdAt: new Date(baseTime.getTime() + i * 1000),
      updatedAt: new Date(baseTime.getTime() + i * 1000),
    });
  }
  db.restaurants.insertMany(batch, { ordered: true });
}

let reviewBatch = [];
for (let i = 0; i < restaurantCount; i++) {
  for (let j = 0; j < reviewsPerRestaurant; j++) {
    const review = {
      _id: new ObjectId(),
      author: new ObjectId(),
      entityType: "Restaurant",
      entity: restaurantIds[i],
      rating: 3 + ((i + j) % 3),
      title: `Synthetic review ${i}-${j}`,
      content: "Generated benchmark fixture; contains no user content.",
      createdAt: new Date(baseTime.getTime() + i * reviewsPerRestaurant + j),
      updatedAt: new Date(baseTime.getTime() + i * reviewsPerRestaurant + j),
    };
    if (j === 0) review.restaurant = restaurantIds[i];
    reviewBatch.push(review);
    if (reviewBatch.length === reviewBatchSize) {
      db.reviews.insertMany(reviewBatch, { ordered: true });
      reviewBatch = [];
    }
  }
}
if (reviewBatch.length !== 0) db.reviews.insertMany(reviewBatch, { ordered: true });

printjson({
  database: db.getName(),
  restaurants: db.restaurants.countDocuments(),
  reviews: db.reviews.countDocuments(),
  shape: "Express-compatible restaurant and review documents",
  synthetic: true,
});
