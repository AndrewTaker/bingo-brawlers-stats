import { createRouter, createWebHistory } from 'vue-router';
import PlayersView from "../views/PlayersView.vue"
import PlayerProfileView from "../views/PlayerProfileView.vue"
import SeasonsView from "../views/SeasonsView.vue"
import SquaresView from "../views/SquaresView.vue"
import MatchesView from "../views/MatchesView.vue"
import MatchDetailView from "../views/MatchDetailView.vue"
import ScoresView from "../views/ScoresView.vue"
import StatsView from "../views/StatsView.vue"
import LoginView from "../views/LoginView.vue"
import UsersView from "../views/UsersView.vue"
import { isAuthed, isSuperuser } from '../auth';

const routes = [
	{
		path: '/',
		redirect: '/matches',
	},
	{
		path: '/players',
		name: 'players',
		component: PlayersView,
	},
	{
		path: '/players/:id',
		name: 'player-profile',
		component: PlayerProfileView,
	},
	{
		path: '/seasons',
		name: 'seasons',
		component: SeasonsView,
	},
	{
		path: '/squares',
		name: 'squares',
		component: SquaresView,
	},
	{
		path: '/matches',
		name: 'matches',
		component: MatchesView,
	},
	{
		path: '/matches/:id',
		name: 'match-detail',
		component: MatchDetailView,
	},
	{
		path: '/scores',
		name: 'scores',
		component: ScoresView,
	},
	{
		path: '/stats',
		name: 'stats',
		component: StatsView,
	},
	{
		path: '/login',
		name: 'login',
		component: LoginView,
	},
	{
		path: '/users',
		name: 'users',
		component: UsersView,
	},
];

export const router = createRouter({
	history: createWebHistory(), // Uses normal browser history (Clean URLs: /players instead of /#/players)
	routes,
});

router.beforeEach((to) => {
	if (to.name === 'users' && !isSuperuser()) {
		return { name: 'login' };
	}
	if (to.name === 'login' && isAuthed()) {
		return { name: 'players' };
	}
});
