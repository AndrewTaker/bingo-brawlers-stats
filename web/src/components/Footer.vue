<template>
  <footer class="footer">
    <div class="footer-content">
      <div class="footer-brand">
        <p class="brand-name">Bingo Brawlers Stats</p>
        <p class="brand-desc">Elden Ring Bingo Match & Player Tracking</p>
      </div>

      <div class="footer-links">
        <p class="links-header">Official Channels</p>
        <ul>
          <li>
            <a href="https://bingobrawlers.com" target="_blank" rel="noopener noreferrer">
              Official Website
            </a>
          </li>
          <li>
            <a href="https://www.twitch.tv/captain_domo" target="_blank" rel="noopener noreferrer">
              Twitch Channel
            </a>
          </li>
          <li>
            <a href="https://www.youtube.com/@bingobrawlers" target="_blank" rel="noopener noreferrer">
              YouTube
            </a>
          </li>
          <li>
            <a href="https://discord.gg/PfXaG9WYsy" target="_blank" rel="noopener noreferrer">
              Discord Community
            </a>
          </li>
        </ul>
      </div>
    </div>
  </footer>
</template>

<style scoped>
.footer {
  margin-top: auto;
  padding: 1.5rem 0;
  border-top: 1px solid;
}

.footer-content {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 1.5rem;
  padding-bottom: 1rem;
}

.brand-name {
  font-weight: bold;
  margin: 0 0 0.25rem 0;
}

.brand-desc {
  margin: 0;
}

.links-header {
  font-weight: bold;
  margin: 0 0 0.5rem 0;
}

.footer-links ul {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.footer-bottom {
  padding-top: 0.5rem;
}
</style>
